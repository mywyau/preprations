# Preparations

A text-first study repo for generalist software engineering interviews, using Meta as the target. Each chapter teaches the material in the repo and ends with questions you can use for revision. The reading links go deeper into specific topics. The runnable examples use Go and the standard library.

| Chapter | What you’ll study |
| --- | --- |
| [Data structures and algorithms](algorithms/README.md) | Complexity, invariants, collections, search, trees, graphs, and reusable problem-solving patterns |
| [Coding exercises](algorithms/exercises.md) | Interview-style problems with inputs, hints, solution outlines, and follow-ups |
| [Go and engineering practice](go.md) | Go semantics, error handling, testing, debugging, and safe changes |
| [Operating systems and Go concurrency](systems/operating-systems.md) | Processes, memory, I/O, synchronisation, cancellation, and backpressure |
| [Networking and HTTP](systems/networking.md) | DNS, transport, TLS, HTTP, caching, and request troubleshooting |
| [Databases and storage](systems/databases.md) | Data models, SQL, indexes, transactions, and persistence |
| [Distributed systems and reliability](systems/distributed-systems.md) | Replication, partitioning, consistency, messaging, and failure handling |
| [System design](design/system-design.md) | Capacity estimates, read and write paths, bottlenecks, and trade-offs |
| [Product architecture](design/product-architecture.md) | APIs, pagination, permissions, client behaviour, and evolution |
| [Behavioural and interview preparation](interviewing/README.md) | Role research, project stories, interview format, and practice rubrics |

To revise a section, explain the idea from memory, predict the worked example’s outcome, then answer its revision questions before revealing the answers. When you get stuck, use the follow-up reading for that particular idea.

## Run the examples

From the repo root with Go installed:

```sh
go run ./algorithms/examples.go
go run -race ./systems/worker_pool.go
```

## Meta interview format

Meta’s published generalist SWE guide describes coding, design, and behavioural interviews. Its design section covers both system design and product architecture. The coding chapter here prioritises the classic interview format described in that guide. Use the preparation material in your Career Profile and confirm your specific rounds, design track, coding tools, and AI rules with your recruiter. The two PDFs linked below are publicly hosted copies of Meta’s guides. [Technical Screen Guide](https://d3no4ktch0fdq4.cloudfront.net/public/course/files/Meta_SWE_tech_screen_guide.pdf) · [Full Loop Interview Guide](https://d3no4ktch0fdq4.cloudfront.net/public/course/files/Meta_SWE_full_loop_guide.pdf)
