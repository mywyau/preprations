# Distributed systems and reliability

## Replicate for redundancy and partition for scale

**Replication** stores copies of the same data across machines. In a leader-based design, the leader accepts writes and followers apply them. If followers apply asynchronously, reads from a follower can return older values. Synchronously waiting for multiple durable copies can reduce acknowledged write loss at the cost of latency and availability when those copies are unreachable. Define when a write is acknowledged, which copies satisfy that condition, and what the system does when a leader changes.

**Partitioning**, or sharding, assigns different records to different machines. Hashing a key spreads load if traffic is distributed across many keys and queries tend to address one key. Range partitioning makes range scans easier, but new writes can cluster at the end of a time-based range. Partitioning a feed by viewer makes reads local to a shard. A very active viewer or unusually popular content can still create hotspots. Explain how the application routes requests, moves data when shards grow, and serves cross-shard queries. A replica of a shard and a new shard solve different capacity and failure problems.

## Choose guarantees per operation

**Linearizability** gives operations the appearance of an instantaneous effect between invocation and response, in real-time order across clients. **Read-your-writes** ensures a client can observe its own completed updates. **Eventual consistency** says replicas converge after updates stop and communication resumes, under the system’s assumptions. It leaves open how stale a particular read can be. A reaction count can often tolerate delayed updates. A user removing a viewer’s access to a private item needs a carefully defined revocation guarantee.

During a network partition, a design that provides linearizable reads and writes may have to reject requests when it cannot establish the required agreement. A design that continues accepting independent writes needs a rule for resolving conflicting versions. A majority quorum lets two majorities overlap, but overlap alone is insufficient for a correct protocol. Leader election, versioning, and rules about which value can be committed determine the guarantee. Consensus protocols such as Raft agree on a sequence of operations despite some unavailable replicas.

## Cache and queue with a failure story

**Cache-aside** reads the cache first, loads from the origin on a miss, and fills the cache with the result. Invalidate or update derived copies on writes. A TTL limits how long a particular entry serves after it is set, but a stale fill can race with invalidation. For a sensitive read, check the authoritative record or use a protocol that detects stale versions. A popular key expiring can cause a stampede. Coalescing concurrent misses, varying expiry times across keys, and serving explicitly allowed stale responses can protect the backing store.

A **queue** absorbs short bursts and lets producers and consumers operate independently. For at-least-once delivery, a worker may process the same item again if its acknowledgment is lost. Use a stable event ID and make the outcome idempotent. If the side effect and its processed-event record share a database, commit both in one transaction. When calling an external provider, use its idempotency support if the contract requires the same effect once. Choose an ordering key for events that must be processed in order and name the consequences when workers receive information out of order.

The **transactional outbox** stores a business change and a pending event in the same database transaction. A relay publishes committed events. If the relay crashes after publishing and before recording completion, it can publish again. The consumer still needs duplicate handling. The outbox avoids the gap in which the app saves the business record and then crashes before issuing a separate publish.

## Worked example: notification backlog

A notification service receives 8,000 jobs per second for 30 seconds, while workers process 5,000 per second. Starting empty, it accumulates 90,000 jobs during the burst. If arrivals return to 2,000 per second, the service has 3,000 per second of spare throughput, giving roughly 30 seconds to drain the backlog. This ignores retries, uneven shard load, and job cost variability, so state it as a first estimate.

Monitor **oldest pending age** as well as depth. If security alerts and promotional messages share the queue, an overloaded path can delay the jobs with the strictest objective. Use independently bounded capacity or explicit priorities with a plan for starvation. At the consumer, persist or pass through a stable delivery ID. Track attempts, successful deliveries, duplicate suppression, and age by notification type.

## Observability and recovery

A **service-level indicator** (SLI) is a measured property such as the fraction of eligible requests completing within 300 ms. An **objective** (SLO) gives that measure a target over a window. An availability objective of 99.9% allows a 0.1% error budget for the stated period and request population. Monitor latency, traffic, errors, and saturation. Record comparable numbers across regions and routes so that one overloaded dependency can be found without guessing from a global average. Use bounded retries and deadlines to prevent callers from multiplying load during an incident. [Google SRE, Service Level Objectives](https://sre.google/sre-book/service-level-objectives/) · [Google SRE, Monitoring Distributed Systems](https://sre.google/sre-book/monitoring-distributed-systems/)

## Quick revision

1. A user publishes a post and cannot see it after refreshing. How might replication cause it, and which guarantee would help?
2. What happens if a consumer commits its effect and then crashes before acknowledging the message?
3. Why might increasing a cache TTL improve latency while making a product worse?
4. A service handles 50,000 requests per second and its downstream dependency can handle 20,000. When does the queue eventually drain?

<details>
<summary>Answers</summary>

1. The refreshed request may reach a lagging replica. Read-your-writes can be provided by routing to the leader or waiting until the selected replica catches up to the client’s write version.
2. The message can be redelivered. The consumer should recognise its stable identifier and return success without repeating the effect.
3. More requests can be served from cache, but changed values may stay stale longer. Think about the consequences for revoked permissions or removed content.
4. Only once sustained usable downstream capacity exceeds admitted demand. For example, adding capacity or shedding unneeded work can create a positive drain rate.

</details>

## Further reading

- Focus on retry budgets, load shedding, and overload signals. [Google SRE, Handling Overload](https://sre.google/sre-book/handling-overload/)
- Read the cache miss, lease, and failure discussion in a real large-scale cache design. [Scaling Memcache at Facebook](https://www.usenix.org/conference/nsdi13/technical-sessions/presentation/nishtala)
- Read the data model and cache architecture, then explain the operations the design optimises. [TAO: Facebook’s Distributed Data Store for the Social Graph](https://www.usenix.org/conference/atc13/technical-sessions/presentation/bronson)
