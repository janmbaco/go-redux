// Package batch composes typed reductions into a private, validated candidate.
package batch

import (
	"errors"
	"fmt"
)

// Phase identifies the step of Apply that failed.
type Phase string

const (
	PhaseConfiguration Phase = "configuration"
	PhaseIsolation     Phase = "isolation"
	PhaseReduction     Phase = "reduction"
	PhaseValidation    Phase = "validation"
)

// Error identifies a failure in Apply. ActionIndex is zero-based for a
// reduction failure and -1 for other phases. Unwrap returns the cause.
type Error struct {
	Phase       Phase
	ActionIndex int
	Cause       error
}

func (e *Error) Error() string {
	if e.Phase == PhaseReduction {
		return fmt.Sprintf("batch %s at action %d: %v", e.Phase, e.ActionIndex, e.Cause)
	}
	return fmt.Sprintf("batch %s: %v", e.Phase, e.Cause)
}

func (e *Error) Unwrap() error { return e.Cause }

// Apply isolates base, reduces actions in slice order, and validates the final
// candidate. Each reducer sees the candidate from the preceding step. All
// three callbacks are required, even for an empty batch, which still isolates
// and validates base. On error, Apply stops and returns the zero value of S
// and an *Error. Apply does not publish state or notify observers.
//
// isolate must leave base untouched and detach all mutable data reachable
// from it that the candidate could expose. Sharing immutable data is safe.
// reduce may update exclusively owned candidate data. It must leave the
// actions and their reachable data untouched and must detach any mutable
// action data incorporated into the candidate. validate must only inspect the
// candidate. Callbacks must be deterministic and must not publish, retain or
// expose the candidate or perform external effects.
//
// Concurrent calls may share base and actions while they are read-only and
// the callbacks obey these rules. The caller owns synchronization with writers
// and any later commit of a successful candidate.
func Apply[S, A any](
	base S,
	actions []A,
	isolate func(S) (S, error),
	reduce func(S, A) (S, error),
	validate func(S) error,
) (S, error) {
	var zero S
	if isolate == nil || reduce == nil || validate == nil {
		return zero, &Error{PhaseConfiguration, -1, errors.New("isolate, reduce and validate callbacks are required")}
	}

	candidate, err := isolate(base)
	if err != nil {
		return zero, &Error{PhaseIsolation, -1, err}
	}
	for index, action := range actions {
		candidate, err = reduce(candidate, action)
		if err != nil {
			return zero, &Error{PhaseReduction, index, err}
		}
	}
	if err := validate(candidate); err != nil {
		return zero, &Error{PhaseValidation, -1, err}
	}
	return candidate, nil
}
