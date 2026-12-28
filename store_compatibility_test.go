package redux_test

import (
	"errors"
	"testing"

	"github.com/janmbaco/go-infrastructure/v2/logs"
	redux "github.com/janmbaco/go-redux/v2"
	"github.com/janmbaco/go-redux/v2/handlers"
)

func TestStoreDispatch_ShouldPublishEarlierUpdate_WhenLaterHandlerFails(t *testing.T) {
	// Arrange
	logger := logs.NewLogger()
	logger.Mute()
	store := redux.NewStore(1, logger)
	defer store.Close()

	action := redux.NewAction[int]("compatibility/add")
	rejected := errors.New("second handler rejected the action")
	first := handlers.NewActionHandlerBuilder[int]().
		On(action, func(state, amount int) int { return state + amount }).
		Build()
	second := handlers.NewActionHandlerBuilder[int]().
		On(action, func(state, amount int) (int, error) { return state, rejected }).
		Build()
	for _, handler := range []handlers.ActionHandler[int]{first, second} {
		if err := store.AddModule(handler); err != nil {
			t.Fatal(err)
		}
	}
	var received []int
	callback := func(state int) { received = append(received, state) }
	if err := store.Subscribe(&callback); err != nil {
		t.Fatal(err)
	}

	// Act
	err := store.Dispatch(action.With(2))

	// Assert
	if !errors.Is(err, rejected) {
		t.Fatalf("expected second handler error, got %v", err)
	}
	if state := store.GetState(); state != 3 {
		t.Fatalf("expected earlier update to persist, got %d", state)
	}
	if len(received) != 1 || received[0] != 3 {
		t.Fatalf("expected a notification for the earlier update, got %v", received)
	}
}

func TestStoreGetState_ShouldShareReferences_WhenStateContainsAMap(t *testing.T) {
	// Arrange
	logger := logs.NewLogger()
	logger.Mute()
	type state struct{ Accounts map[string]map[string]int }
	base := state{Accounts: map[string]map[string]int{"central": {"bolts": 1}}}
	store := redux.NewStore(base, logger)
	defer store.Close()

	// Act
	snapshot := store.GetState()

	// Assert
	snapshot.Accounts["central"]["bolts"] = 2
	if base.Accounts["central"]["bolts"] != 2 || store.GetState().Accounts["central"]["bolts"] != 2 {
		t.Fatal("expected GetState to share nested references")
	}
}
