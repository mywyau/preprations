# Preparations

A text-first study repo for generalist software engineering interviews, using Meta as the target. Each chapter teaches the material in the repo and ends with questions you can use for revision. The reading links go deeper into specific topics. The runnable examples use the Go or Java standard library.

| Chapter | What you’ll study |
| --- | --- |
| [Data structures and algorithms](algorithms/README.md) | Complexity, invariants, collections, search, trees, graphs, and reusable problem-solving patterns |
| [Big O and complexity analysis](algorithms/complexity.md) | How to derive time and space bounds for loops, recursion, graph traversals, and Go operations |
| [Big O exercises](algorithms/complexity-exercises.md) | Practice analysing code and checking your reasoning against worked answers |
| [Coding exercises](algorithms/exercises.md) | Interview-style problems with inputs, hints, solution outlines, and follow-ups |
| [More algorithms and when to use them](algorithms/additional-patterns.md) | Greedy algorithms, heaps, pointer techniques, Dijkstra, union-find, and tries |
| [Go and engineering practice](go.md) | Go semantics, error handling, testing, debugging, and safe changes |
| [Operating systems and Go concurrency](systems/operating-systems.md) | Processes, memory, I/O, synchronisation, cancellation, and backpressure |
| [Networking and HTTP](systems/networking.md) | DNS, transport, TLS, HTTP, caching, and request troubleshooting |
| [Databases and storage](systems/databases.md) | Data models, SQL, indexes, transactions, and persistence |
| [Database design and data modelling](systems/data-modelling.md) | Worked models for tasks, order history, and social follows, with schemas, constraints, and queries |
| [Distributed systems and reliability](systems/distributed-systems.md) | Replication, partitioning, consistency, messaging, and failure handling |
| [System design](design/system-design.md) | Capacity estimates, read and write paths, bottlenecks, and trade-offs |
| [System design numbers and capacity estimation](design/capacity-estimation.md) | What to remember and how to work out requests per second, storage, bandwidth, latency, and queue capacity |
| [Direct messaging design](design/messaging.md) | Ordering, durable sends, deduplicated delivery, and offline catch-up |
| [Video upload and playback design](design/video-pipeline.md) | Resumable uploads, background encoding, storage, CDNs, and playback |
| [APIs and API design](design/api-design.md) | HTTP contracts, resource design, pagination, retries, concurrent edits, and API evolution |
| [Product architecture](design/product-architecture.md) | APIs, pagination, permissions, client behaviour, and evolution |
| [Behavioural and interview preparation](interviewing/README.md) | Role research, project stories, interview format, and practice rubrics |
| [Developing with Codex](codex-workflow.md) | Task briefs, verification, reviewing diffs, repository guidance, and worktrees |

To revise a section, explain the idea from memory, predict the worked example’s outcome, then answer its revision questions before revealing the answers. When you get stuck, use the follow-up reading for that particular idea.

## Run the examples

Run the Go examples from the repo root with Go 1.21 or later.

```sh
go run ./algorithms/examples.go
go run ./algorithms/patterns/main.go
go run -race ./systems/worker_pool.go
```

Run the Java algorithm examples from the repo root with JDK 11 or later.

```sh
java algorithms/java/AlgorithmExamples.java
java algorithms/java/PatternExamples.java
```

## Meta interview format

Meta’s published generalist SWE guide describes coding, design, and behavioural interviews. Its design section covers both system design and product architecture. The coding chapter here prioritises the classic interview format described in that guide. Use the preparation material in your Career Profile and confirm your specific rounds, design track, coding tools, and AI rules with your recruiter. The two PDFs linked below are publicly hosted copies of Meta’s guides. [Technical Screen Guide](https://d3no4ktch0fdq4.cloudfront.net/public/course/files/Meta_SWE_tech_screen_guide.pdf) · [Full Loop Interview Guide](https://d3no4ktch0fdq4.cloudfront.net/public/course/files/Meta_SWE_full_loop_guide.pdf)
