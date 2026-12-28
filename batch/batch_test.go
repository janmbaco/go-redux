package batch_test

import (
	"errors"
	"slices"
	"sync"
	"testing"

	"github.com/janmbaco/go-redux/v2/batch"
)

type inventory map[string]map[string][]*int

func newInventory() inventory {
	count := 10
	return inventory{"central": {"bolts": {&count}}}
}

func isolateInventory(base inventory) (inventory, error) {
	candidate := make(inventory, len(base))
	for location, items := range base {
		copies := make(map[string][]*int, len(items))
		for item, counts := range items {
			detached := slices.Clone(counts)
			for index, count := range counts {
				value := *count
				detached[index] = &value
			}
			copies[item] = detached
		}
		candidate[location] = copies
	}
	return candidate, nil
}

func updateInventory(state inventory, delta int) (inventory, error) {
	count := state["central"]["bolts"][0]
	*count += delta
	return state, nil
}

func TestApply_ShouldDiscardLateFailure_WhenCandidateHasNestedReferences(t *testing.T) {
	rejected := errors.New("rejected after mutation")
	for _, tc := range []struct {
		name  string
		phase batch.Phase
		index int
	}{
		{"last action", batch.PhaseReduction, 1},
		{"final validation", batch.PhaseValidation, -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			base := newInventory()
			items := base["central"]
			counts := items["bolts"]
			pointer := counts[0]
			validated := false
			reduce := func(state inventory, delta int) (inventory, error) {
				state, _ = updateInventory(state, delta)
				items := state["central"]
				updated := *items["bolts"][0]
				items["bolts"][0] = &updated
				items["extra"] = []*int{&updated}
				state["other"] = items
				if delta < 0 && tc.phase == batch.PhaseReduction {
					return state, rejected
				}
				return state, nil
			}
			validate := func(state inventory) error {
				validated = true
				if got := *state["central"]["bolts"][0]; got != 11 {
					t.Fatalf("validation saw %d, want 11", got)
				}
				return rejected
			}

			// Act
			candidate, err := batch.Apply(base, []int{3, -2}, isolateInventory, reduce, validate)

			// Assert
			var failure *batch.Error
			if candidate != nil || !errors.Is(err, rejected) || !errors.As(err, &failure) ||
				failure.Phase != tc.phase || failure.ActionIndex != tc.index {
				t.Fatalf("expected no candidate and %s failure at %d, got %v, %v", tc.phase, tc.index, candidate, err)
			}
			if validated != (tc.phase == batch.PhaseValidation) {
				t.Fatalf("unexpected validator execution: %v", validated)
			}
			if len(base) != 1 || len(items) != 1 || counts[0] != pointer ||
				base["central"]["bolts"][0] != pointer || *pointer != 10 {
				t.Fatal("candidate changes leaked into base or its existing references")
			}
		})
	}
}

func TestApply_ShouldDetachAndValidate_WhenBatchIsEmpty(t *testing.T) {
	// Arrange
	base := newInventory()
	validated := false
	reduce := func(inventory, int) (inventory, error) {
		t.Fatal("empty batch called reducer")
		return nil, nil
	}
	validate := func(inventory) error { validated = true; return nil }

	// Act
	candidate, err := batch.Apply(base, nil, isolateInventory, reduce, validate)

	// Assert
	if err != nil || !validated {
		t.Fatalf("empty batch failed to isolate or validate: %v", err)
	}
	*candidate["central"]["bolts"][0] = 4
	if *base["central"]["bolts"][0] != 10 {
		t.Fatal("empty batch returned a shared mutable candidate")
	}
}

func TestApply_ShouldIsolateConcurrentCandidates_WhenReadersShareBaseAndActions(t *testing.T) {
	// Arrange
	base := newInventory()
	actions := []int{1, 2}
	validate := func(inventory) error { return nil }

	// Act
	var workers sync.WaitGroup
	for range 24 {
		workers.Go(func() {
			candidate, err := batch.Apply(base, actions, isolateInventory, updateInventory, validate)
			if err != nil {
				t.Error(err)
				return
			}
			count := candidate["central"]["bolts"][0]
			if *count != 13 {
				t.Errorf("candidate count = %d, want 13", *count)
			}
			*count *= 2
		})
	}
	workers.Wait()

	// Assert
	if *base["central"]["bolts"][0] != 10 {
		t.Fatal("concurrent candidate writes reached base")
	}
}

func TestApply_ShouldStopBeforeReducing_WhenIsolationFails(t *testing.T) {
	// Arrange
	rejected := errors.New("cannot isolate")
	isolate := func(int) (int, error) { return 12, rejected }
	reduce := func(int, int) (int, error) {
		t.Fatal("reducer ran after isolation failed")
		return 0, nil
	}
	validate := func(int) error {
		t.Fatal("validator ran after isolation failed")
		return nil
	}

	// Act
	candidate, err := batch.Apply(1, []int{2}, isolate, reduce, validate)

	// Assert
	var failure *batch.Error
	if candidate != 0 || !errors.Is(err, rejected) || !errors.As(err, &failure) ||
		failure.Phase != batch.PhaseIsolation || failure.ActionIndex != -1 {
		t.Fatalf("expected isolation error and zero candidate, got %d, %v", candidate, err)
	}
}

func TestApply_ShouldRejectMissingPolicy_BeforeCallingAnyCallback(t *testing.T) {
	// Arrange
	isolate := func(int) (int, error) {
		t.Fatal("isolation ran with incomplete configuration")
		return 0, nil
	}
	validate := func(int) error { return nil }

	// Act
	candidate, err := batch.Apply(1, []int{2}, isolate, nil, validate)

	// Assert
	var failure *batch.Error
	if candidate != 0 || !errors.As(err, &failure) || failure.Phase != batch.PhaseConfiguration || failure.ActionIndex != -1 {
		t.Fatalf("expected configuration error and zero candidate, got %d, %v", candidate, err)
	}
}
