# System design numbers and capacity estimation

Know a few unit conversions and how to derive request rates, storage, bandwidth, and concurrency. Use round assumptions for the workload, say where they came from, and explain which design decision they change. Meta’s SWE guide calls out quantitative analysis as part of scoping a design. [Meta SWE Full Loop Interview Guide](https://d3no4ktch0fdq4.cloudfront.net/public/course/files/Meta_SWE_full_loop_guide.pdf)

## Values to know from memory

| Quantity | Value or useful anchor |
| --- | --- |
| Time | `86,400 s/day`, approximately `100,000 s/day` for a first estimate. A 30-day month has `2,592,000 s`. |
| Request rate | `1 million/day ≈ 12/s`. `1,000/s ≈ 86 million/day`. |
| Latency units | `1 s = 1,000 ms`, `1 ms = 1,000 µs`, `1 µs = 1,000 ns`. |
| Data size | `1 kB = 1,000 B`, `1 MB = 10⁶ B`, `1 GB = 10⁹ B`, `1 TB = 10¹² B`. Binary units such as `1 GiB = 2³⁰ B` are common for memory. |
| Network rate | `8 bits = 1 byte`. `1 Gbit/s = 125 MB/s` before overhead. |
| Time-based availability over 30 days | `99.9%` allows about `43 min` unavailable. `99.99%` allows about `4.3 min`. |

Use a consistent unit convention. An availability objective based on successful requests has a budget in **requests**, so a 99.9% target out of 50 million eligible requests permits 50,000 failures under that definition. The time equivalents above apply when the indicator measures uptime. [NIST guide to SI prefixes](https://www.nist.gov/pml/special-publication-811/nist-guide-si-chapter-4-two-classes-si-units-and-si-prefixes) · [Google SRE Availability Table](https://sre.google/sre-book/availability-table/)

### Latency orders of magnitude

Think in **hundreds of nanoseconds** for a random memory access, **tens to hundreds of microseconds** for a small SSD read under favourable conditions, **sub-millisecond to a few milliseconds** for an in-region network round trip depending on the path, and **tens to hundreds of milliseconds** between distant regions. These are rough scale anchors. Device, payload, queue depth, geography, and load determine the actual number. A database request also includes work such as serialisation, query execution, and queueing. Use measurements when sizing a specific backend. [Jeff Dean, Software Engineering Advice from Building Large-Scale Distributed Systems](https://web.stanford.edu/class/archive/cs/cs295/cs295.1086/lectures/jd.pdf) · [Dive into Deep Learning, Hardware](https://d2l.ai/chapter_computational-performance/hardware.html)

## Estimate the resource that drives the design

| Resource | First calculation | Details to add when useful |
| --- | --- | --- |
| Reads or writes per second | `daily users × actions per user per day ÷ 86,400` | Estimate reads and writes separately. Convert actions like a feed open into API calls and backend operations. |
| Peak load | `average rate × assumed peak factor` | Use a measured or stated peak when available. Check concentration by region, tenant, or key. |
| Stored data | `writes/day × bytes/write × retention days × copies` | Use total copies including the primary. Add index, metadata, backups, and log overhead separately. |
| Payload bandwidth | `operations/sec × bytes/operation` | Calculate ingress and egress separately. Multiply by eight for bits/sec. Account for compression, cache hits, and traffic between replicas where relevant. |
| Average work in flight | `throughput × mean time in system` | Keep the rate and duration in consistent units. Use averages measured over the same stable boundary. This is Little’s Law. |
| Queue growth | `(admitted jobs/sec − completed jobs/sec) × time` | Apply it to a window with approximately constant rates. During recovery, divide backlog by spare completion capacity after new arrivals. |
| CPU demand | `requests/sec × CPU seconds/request` | This estimates busy cores for the measured workload. Size for headroom and measure sustainable throughput and tail latency. |

Little’s Law uses a long-run average, such as 2,000 requests/sec times 50 ms average time in service, giving 100 requests in flight on average. Time in the system includes queueing when the boundary includes the queue. A p99 latency belongs in a tail-latency objective, while the formula here uses mean time. [MIT OpenCourseWare, Queues and Little’s Law](https://ocw.mit.edu/courses/1-225j-transportation-flow-systems-fall-2002/55cc67c8b32d96052f72a4a7ead51393_lec8queues.pdf#page=6)

## Worked estimate: a read-heavy API

An endpoint serves 3 million daily users and each makes eight requests. Each successful response contains 12 kB of payload. Assume a 5× peak and one origin read per cache miss.

1. **Traffic.** `3M × 8 = 24M` requests/day. `24M ÷ 86,400 ≈ 278` requests/sec on average, or about `1,400` at the assumed peak.
2. **Payload.** `1,400 × 12 kB ≈ 16.8 MB/s`, which is about `134 Mbit/s` to clients before overhead.
3. **Origin.** A 95% hit rate gives `1,400 × 0.05 = 70` origin reads/sec at peak. At 90%, it’s `140`. During a cache outage, origin load could rise to `1,400`, or 20× the first estimate. If origin capacity is closer to 140, describe how to cap concurrent fills, coalesce duplicate requests, or reduce work until the cache recovers.
4. **Sensitivity.** If each request needs four independent storage lookups on a miss, 70 misses/sec become 280 lookups/sec. Batching may lower network calls while leaving the number of records read unchanged. Track whichever resource is limiting throughput.

For a separate write path, assume 2 million events per day at 700 bytes each, retained for 90 days in three complete copies. That is `1.4 GB/day × 90 × 3 = 378 GB` of replicated payload. Next ask about retention, the size of the working set, and spikes. The payload footprint by itself cannot tell you the number of database servers required.

## Latency and failure budgets

If an endpoint has a 300 ms p99 target, sketch the critical path. Sequential calls consume time along one path. Independent calls can overlap, but if all results are required, the response still waits for the slowest. Add time for queues, retries, and network hops when setting deadlines. End-to-end p99 is a property of the combined distribution and should be measured directly. As an illustration, if each of 20 independent calls has a 1% chance of missing a common deadline, the chance at least one misses is `1 − 0.99²⁰ ≈ 18%`. Shared infrastructure and load can correlate failures and change that probability. [Google Research, The Tail at Scale](https://research.google/pubs/the-tail-at-scale/)

When the interviewer gives a per-instance capacity, use the measured **safe** throughput at the desired latency. For a 1,400 requests/sec peak and 200 requests/sec per instance, seven live instances cover the estimate. Eight cover the loss of one instance under even routing. For zone-level failure, plan for the capacity that survives the full zone loss. Base the answer on the limiting resource and allow for uneven load.

## Quick revision

1. An API serves 86.4 million requests/day and peaks at 4× its average. What is its peak rate? How much outbound payload bandwidth is that at 25 kB per response?
2. A cache hit rate moves from 99% to 98%. What happens to origin requests under the same client traffic?
3. A queue holds 120,000 messages. Workers finish 8,000/sec and new arrivals continue at 5,000/sec. Roughly how long does it take to drain?
4. A service processes 12,000 requests/sec. Each request uses 2 ms of CPU and has 100 ms average end-to-end latency. Estimate busy CPU cores and average requests in flight.

<details>
<summary>Answers</summary>

1. `1,000 requests/sec` on average and `4,000/sec` at peak. `4,000 × 25 kB = 100 MB/s`, or `800 Mbit/s` of payload.
2. The miss rate doubles from 1% to 2%, so origin traffic doubles if misses have the same cost and every miss goes to origin.
3. Spare capacity is `3,000 messages/sec`. Drain time is `120,000 ÷ 3,000 = 40 seconds` if both rates hold.
4. `12,000 × 0.002 = 24` busy CPU cores on average and `12,000 × 0.1 = 1,200` requests in flight. The load behind an individual shard or server can differ from the aggregate.

</details>

## Further reading

- See how user-facing objectives relate to measured latency and reliability. [Google SRE, Service Level Objectives](https://sre.google/sre-book/service-level-objectives/)
- Study the worker, queue, and admission decisions that determine capacity under load. [Google SRE, Handling Overload](https://sre.google/sre-book/handling-overload/)
- Apply the estimates to [a direct messaging service](messaging.md) and [a video upload and playback pipeline](video-pipeline.md).
