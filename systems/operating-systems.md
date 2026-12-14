# Operating systems and Go concurrency

## Processes, threads, and scheduling

A **process** has its own virtual address space and holds resources such as file descriptors. Threads within a process share that address space. Each thread has its own execution state, including registers, a stack, and an instruction pointer. The OS scheduler assigns runnable threads CPU time. A thread can also be blocked while waiting for I/O or a lock. A context switch preserves enough state to pause one thread and resume another. Frequent switching can add scheduler overhead and disrupt cache locality.

A **system call** requests a kernel service, such as opening a file, accepting a socket, or reading bytes. A syscall crosses into kernel mode, and it may return immediately or wait. A syscall can occur without a thread context switch. A Go **goroutine** is scheduled by the Go runtime onto OS threads. A blocked goroutine can often yield while other goroutines continue. A program can do useful concurrent work on one core by interleaving tasks. Parallel execution requires multiple execution resources.

## Memory and I/O

Virtual addresses are translated to physical memory through page tables. A translation lookaside buffer (TLB) caches recent translations. A page fault means the kernel must resolve a memory access. It could map a zero-filled page on first use, load data from storage, or reject an invalid access. Performance depends on locality. A sequential slice traversal often reuses nearby cache lines, while pointer chasing may touch many unrelated locations.

The **stack** stores call frames and short-lived execution state. Objects that escape a Go function can be allocated on the heap, where garbage collection manages their lifetime. Allocating many live objects increases memory pressure and can add collection work. **Resident memory** reflects pages currently in RAM, while virtual address space also includes mappings whose pages may be absent from RAM.

Writing a file generally transfers data into kernel-managed buffers first. A successful write can precede durability across a crash. File synchronisation asks the system to flush the file’s data and required metadata to storage. A new or renamed directory entry may require synchronising its directory too, depending on the durability contract and platform. In a design interview, specify whether success means accepted, replicated, or durable.

## Shared state and coordination

`count++` is a read, an increment, and a write. Two goroutines can both read `7` and both write `8`, losing an increment. A mutex can protect the entire read-modify-write operation. An atomic increment can protect a single counter. For an invariant spanning several variables, use coordination that covers the entire invariant. Go’s memory model describes the synchronisation operations that make writes visible across goroutines. [The Go Memory Model](https://go.dev/ref/mem)

A **data race** involves concurrent accesses to the same memory, with at least one write and insufficient synchronisation. A **logical race** can survive race detection. For example, individually locking a stock check and a later decrement allows a second checkout to buy the same last item between the two operations. Put the entire check-and-update in one protected operation.

**Deadlock** occurs when participants wait on work that can never progress. If one path locks `users` then `orders`, and another locks `orders` then `users`, each can acquire one lock and block forever. A consistent lock order removes that cycle. Go channels can also deadlock when a sender waits for a receiver that has already exited. Decide who owns each channel and who closes it. A channel with many senders should be closed by a coordinator after the senders have finished.

## Worked example: a bounded worker pool

[worker_pool.go](worker_pool.go) processes a fixed batch of jobs with at most three active workers. The producer sends jobs through an unbuffered channel. If workers are occupied, the producer waits and the pool applies **backpressure**. The workers send results to a collector, and a coordinator closes the results channel after all workers exit. Both the producer and workers observe cancellation while waiting on channel operations. The example uses `context.WithTimeout` for the deadline.

The output is sorted for readability because parallel completion order can vary. Imagine a stream whose consumer stops early. The producer and workers can exit when cancellation is signalled. Any real blocking I/O inside a worker also needs to accept the context or enforce a deadline. Putting a cancellable check around a blocking operation cannot interrupt the operation itself. [Go Concurrency Patterns](https://go.dev/blog/pipelines)

When a service starts queueing, measure both how long a job waits and how long it runs. An arrival rate of 120 jobs per second with three workers averaging 40 ms of service time each exceeds a rough capacity of 75 jobs per second. A larger buffer buys time during a burst, but sustained excess demand needs a change in work, capacity, or admission rate.

## Quick revision

1. How can a Go service have many in-flight requests while using only a few OS threads?
2. Two transfers each need to lock two account records. How can they acquire the locks safely regardless of transfer direction?
3. What can still go wrong in a service that passes `go test -race`?
4. Why can a service with low average CPU still have high tail latency?

<details>
<summary>Answers</summary>

1. Goroutines waiting for network I/O can be parked by the runtime while runnable goroutines use available OS threads.
2. Define a global order such as account ID and acquire locks in that order. Handle transfers between the same account as a special case if allowed by the contract.
3. An input may exercise an untested data race. Logical races, goroutine leaks, deadlocks, and account invariants split across separately locked operations can also remain.
4. Requests can queue behind a hot lock, a slow dependency, a saturated worker pool, or an overloaded shard. Aggregate idle CPU can coexist with a bottleneck on one resource.

</details>

## Further reading

- Read the sections on processes, address spaces, threads, locks, and I/O devices. [Operating Systems: Three Easy Pieces](https://pages.cs.wisc.edu/~remzi/OSTEP/)
- Study where to put cancellation in sends, receives, and fan-in. [Go Concurrency Patterns](https://go.dev/blog/pipelines)
- Read the synchronisation examples for channel sends and locks. [The Go Memory Model](https://go.dev/ref/mem)
