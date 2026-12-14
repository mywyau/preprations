# Go and engineering practice

## Values, slices, and interfaces

Go passes arguments by value. A pointer argument copies the pointer and can still refer to shared state. A slice argument copies its header, which describes part of a backing array. Changing an existing element through that slice can change an element visible to the caller. Appending updates the local header and may keep using the same backing array if there is capacity. Return the updated slice, and create a copy when the function promises to preserve the input.

For example, start with `values := []int{1, 2, 3}` and take `prefix := values[:2]`. Appending `9` to `prefix` has room in the same array and changes `values[2]` to `9`. If you want appends to force allocation, a full slice expression such as `values[:2:2]` caps the subslice’s capacity. It still shares the first two elements. To isolate element writes as well, copy the elements into an independent slice. [Effective Go, slices](https://go.dev/doc/effective_go#slices)

A Go interface value holds a dynamic type and a dynamic value. Returning a nil `*MyError` as an `error` gives an interface whose dynamic type is `*MyError`. That interface compares unequal to `nil`. On success, explicitly return `nil` as the error. Make interfaces reflect what the caller actually needs. A function that only reads bytes can take an `io.Reader`, which also makes it easy to test using an in-memory input. [Effective Go, interfaces](https://go.dev/doc/effective_go#interfaces)

## Errors, cancellation, and resource lifetime

An error should help a caller decide what to do and give an operator enough context to diagnose the failure. Wrap causal errors with `%w`, then use `errors.Is` or `errors.As` when you need to branch on their identity or type. A server can log a contextual error internally and return an API response that matches the public contract. Ordinary failures such as malformed input, absent records, or timeouts are part of the function signature. [Working with Errors in Go](https://go.dev/blog/go1.13-errors)

Pass the request context into database and network operations so cancellation and deadlines can propagate. Call the cancel function when you create a derived context with a timeout. Release resources with `defer` after acquisition succeeds. In a loop, deferred calls run when the surrounding function returns, so a long-running loop that acquires resources repeatedly can keep too many alive. Move each iteration’s acquire-use-release into a function if it makes lifetime explicit. [Go Concurrency Patterns](https://go.dev/blog/pipelines)

## Test the behaviour you rely on

Start with the contract. For lower bound, check a hit with duplicates, an absent value between two elements, an empty input, and a value above the last element. A table-driven test gives each case a name, input, and exact outcome. A brute-force implementation is useful as an oracle. For the subarray counter, enumerate all short slices over a small integer range and compare the prefix-map result with a direct scan over all contiguous ranges. It is easier to trust that simple oracle because it follows the definition directly. [Go tutorial, add a test](https://go.dev/doc/tutorial/add-a-test)

Use a test at the boundary where a bug can be seen. A unit test can show that a cursor uses the right tie-breaker. An integration test can show that two requests fighting for the last inventory row cannot both succeed against the real database. Failure-path cases should exercise duplicate requests, cancellation, committed writes with lost acknowledgments, and partial dependencies. Running with `-race` helps detect data races when the test actually exercises the relevant code path. [Go Data Race Detector](https://go.dev/doc/articles/race_detector)

## Debug and change an unfamiliar service

Suppose saving posts intermittently creates duplicates. First reproduce one failure with two requests using the same viewer and post IDs. Record whether they share a request ID and whether either timed out. Inspect the call path for a read followed by an insert and check whether a unique constraint exists. Force the interleaving by pausing both callers after the existence check, then let both continue. If the database accepts two rows, the reproduction supports the hypothesis that the invariant lacks atomic enforcement.

Add the constraint and use an atomic write path that handles a concurrent insert as the desired existing state. If duplicates already exist, define how to merge them and what dependent rows reference before introducing the constraint. Verify existing rows, concurrent requests, and retries after an ambiguous timeout. At release, watch conflict rates, request latency, and support volume. A rollback plan should account for both the code and the changed data contract.

## Quick revision

1. Why can a function that accepts a slice change the caller’s data even though Go passes arguments by value?
2. Why can a nil pointer wrapped in an `error` fail an `err == nil` check?
3. What would you measure before optimising a function suspected of producing tail-latency spikes?
4. How would you test a bug that only appears between a successful database write and delivery of the HTTP response?

<details>
<summary>Answers</summary>

1. Both headers can point to the same backing array, so element writes through either one are visible through the other.
2. The interface has a dynamic type. A nil interface has neither a dynamic type nor a dynamic value.
3. Measure end-to-end latency by endpoint and request shape, then inspect spans or profiles for time spent in that function, including CPU, allocations, lock wait, or dependency calls. Check whether the high percentile moves with the suspected cost.
4. Inject a dropped or interrupted response after the commit, resend the same request identity, and verify that the persisted effect happens once and the retry returns the contractually expected response.

</details>

## Further reading

- Review slices, interfaces, and core idioms. [Effective Go](https://go.dev/doc/effective_go)
- Trace cancellations through goroutines and channels. [Go Concurrency Patterns](https://go.dev/blog/pipelines)
- Read a production incident review and identify the change that reduces recurrence. [Google SRE, Postmortem Culture](https://sre.google/sre-book/postmortem-culture/)
