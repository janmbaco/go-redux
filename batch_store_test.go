package redux_test

import (
	"errors"
	"maps"
	"testing"

	"github.com/janmbaco/go-infrastructure/v2/logs"
	redux "github.com/janmbaco/go-redux/v2"
	"github.com/janmbaco/go-redux/v2/batch"
)

func TestBatchApply_ShouldLeaveStoreUnchangedAndUnnotified_WhenPreparingCandidate(t *testing.T) {
	rejected := errors.New("batch rejected")
	for _, tc := range []struct {
		name          string
		reductionErr  error
		validationErr error
	}{
		{name: "success"},
		{name: "last action rejection", reductionErr: rejected},
		{name: "validation rejection", validationErr: rejected},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			logger := logs.NewLogger()
			logger.Mute()
			base := map[string]map[string]int{"central": {"bolts": 1}}
			store := redux.NewStore(base, logger)
			defer store.Close()
			notifications := 0
			callback := func(map[string]map[string]int) { notifications++ }
			if err := store.Subscribe(&callback); err != nil {
				t.Fatal(err)
			}
			isolate := func(snapshot map[string]map[string]int) (map[string]map[string]int, error) {
				return map[string]map[string]int{"central": maps.Clone(snapshot["central"])}, nil
			}
			reduce := func(candidate map[string]map[string]int, quantity int) (map[string]map[string]int, error) {
				candidate["central"]["bolts"] += quantity
				if quantity == 2 && tc.reductionErr != nil {
					return candidate, tc.reductionErr
				}
				return candidate, nil
			}

			// Act
			candidate, err := batch.Apply(store.GetState(), []int{1, 2}, isolate, reduce,
				func(map[string]map[string]int) error { return tc.validationErr })

			// Assert
			wantErr := tc.reductionErr
			if wantErr == nil {
				wantErr = tc.validationErr
			}
			if !errors.Is(err, wantErr) {
				t.Fatalf("got %v, want %v", err, wantErr)
			}
			if wantErr == nil && candidate["central"]["bolts"] != 4 {
				t.Fatalf("expected private candidate with 4 bolts, got %v", candidate)
			}
			if wantErr != nil && candidate != nil {
				t.Fatalf("unexpected candidate on failure: %v", candidate)
			}
			if base["central"]["bolts"] != 1 || store.GetState()["central"]["bolts"] != 1 || notifications != 0 {
				t.Fatal("candidate leaked into store, base or notifications")
			}
		})
	}
}
