# Typed batches

Use `github.com/janmbaco/go-redux/v2/batch` when you need to evaluate ordered
actions against a state and decide later whether to commit the result.

```go
candidate, err := batch.Apply(base, actions, isolate, reduce, validate)
```

- `isolate` takes the base and returns a candidate with private mutable data.
- `reduce` receives the current candidate and the next typed action. Its result
  becomes the input to the next action. It may edit candidate-owned data.
- `validate` reads the final candidate and checks its invariants.
- All three callbacks are required. An empty action slice still isolates and
  validates the base. The isolation policy defines how to handle a zero or
  empty base, including allocating collections needed by the reducer.
- An error stops processing and returns the zero value of the state type.
  Inspect `*batch.Error` with `errors.As` for the phase and the zero-based
  failing action index. `errors.Is` can match the underlying callback error.
- The caller owns commit, synchronization with writers, and notifications.
  A candidate can be discarded. If publishing requires a current revision,
  the owner must check that revision when committing.

For value-only state an identity policy suffices. For mutable state, clone each
reachable map, slice backing array and pointed-to value the candidate can expose.
A shallow clone of a map of slices still shares the slices. Preserve any aliases
within the private graph that matter to its semantics, and copy mutable action
payloads before incorporating them into the result. The library cannot check
whether a policy detaches a particular graph. Only immutable data may be shared
with the base, the actions or external owners. Callbacks must be deterministic,
avoid external effects, and keep the candidate private. Callback panics propagate
using ordinary Go semantics. Read-only snapshots and actions can be shared by
concurrent evaluations with callbacks that follow the same contract.

The [runnable examples](../batch/example_test.go) start an empty inventory,
add five bolts and withdraw two, and transfer funds through an intermediate
account. Run them with `go test ./batch -run ExampleApply -v`.

## Store compatibility

The v2 Store keeps its existing behavior. `GetState` returns the state by
value under a read lock; referenced data can remain shared after the lock is
released. `Dispatch` handles matching modules in order. A handler error is
returned even if an earlier successful handler changed state and the store
notified its subscribers. Batch evaluation has no Store or event dependency.
