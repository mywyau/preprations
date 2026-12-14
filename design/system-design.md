# System design

## Drive the conversation from requirements to failure modes

Start by naming the users and the two or three actions that must work. Turn broad goals into concrete expectations. Is delivery immediate or within a few minutes? Must a reader see a write as soon as it is acknowledged? What data must survive a region failure? Pick the decisions that would change your design and agree on assumptions aloud. Meta’s generalist guide frames systems design around distributed systems and efficiency, including how local constraints affect larger goals. [Meta SWE Full Loop Interview Guide](https://d3no4ktch0fdq4.cloudfront.net/public/course/files/Meta_SWE_full_loop_guide.pdf)

1. **Scope.** Define the core use cases, success criteria, and boundaries. Note the security and privacy rules that affect the architecture.
2. **Estimate.** Translate active users into reads and writes per second, apply a justified peak factor, and estimate storage and bandwidth when they influence your choices.
3. **Define ownership.** Sketch the persistent records, keys, and APIs. Mark which component is authoritative for each fact.
4. **Draw both paths.** Trace a write and a read through the components. At each asynchronous handoff, state what happens next and what happens after failure.
5. **Deep-dive.** Follow the largest bottleneck or hardest consistency rule. Compare viable choices using the actual workload. Name the failure, user-visible effect, detection signal, and recovery.

[System design numbers and capacity estimation](capacity-estimation.md) covers the values worth remembering, which estimates to make, and how to turn them into design decisions.

## Worked design: a chronological following feed

### Requirements and scale

Users can publish a short post, follow or unfollow an account, and load a paginated timeline. This exercise starts with a chronological feed, text only, and a single serving region. Assume users can delete their posts and that an unfollow or a deletion should take effect on subsequent requests once acknowledged. Feed propagation after a publish can take up to 30 seconds for followers, while authors should see their own completed write on their profile.

Assume 10 million daily active users, 10 feed opens and 0.2 new posts per user per day. That gives roughly 100 million feed opens and 2 million posts per day, or 1,160 opens/sec and 23 posts/sec on average. With a 5× peak factor, design for about 5,800 opens/sec and 116 posts/sec before pagination. If each open averages two page requests, budget about 11,600 peak page requests/sec. At 500 bytes per stored post, raw post payload is roughly 1 GB/day before indexes and replicas. If every post reaches 200 followers on average, it can generate 400 million timeline entries per day. The distribution matters, because one account can have far more followers than average.

### Data and paths

Store posts under `post_id` with `author_id`, `created_at`, body, and deletion state. Index `(author_id, created_at, post_id)` for author timelines. Store follows so you can look up both a viewer’s followed authors and an author’s followers. A fan-out worker can populate `timeline_entries` keyed by viewer and ordered by a stable pair such as `(created_at, post_id)`. Entries hold post IDs, while the authoritative post store holds content and deletion state.

**Publish:** The API authorises the writer and commits the post and an outbox record in the same transaction. It returns the post ID. The profile reads from the authoritative write path or waits for a replica to reach the write’s version. An event relay publishes to a queue. Fan-out workers add entries for followers with an idempotent key of `(viewer_id, post_id)`.

**Read:** Fetch the next chronological slice of candidate IDs, hydrate posts in batches, and filter hidden, deleted, or no-longer-followed content according to the visibility contract. The cursor advances beyond the last **examined** candidate when filtering removes items. This prevents repeated inspection of hidden rows. Limit the amount of work per request and allow a short page when required. If the service uses a cached follow set, invalidate or version it on unfollow, or consult sufficiently fresh authoritative state before serving. The deletion path also needs a policy for cached content and any private attachments.

### Choose when to fan out

| Strategy | Cost paid on | Trade-off for this feed |
| --- | --- | --- |
| Fan-out on read | Each page request | Cheap to publish. Reading requires gathering and merging candidates from followed authors. |
| Fan-out on write | Each publish | Fast viewer reads. A single large account can create millions of writes and delay other fan-out work. |
| Hybrid | Both | Precompute ordinary authors and merge the latest posts from high-fan-out authors at read time. More complex pagination, backfill, and deduplication. |

Start with read-time merging for a limited workload and benchmark how the read cost grows with follow count. For the assumed read-heavy workload, precomputed viewer timelines can bound the common read path. Add the hybrid treatment when high-fan-out accounts dominate queue age or write amplification. When an author changes categories, fetch or materialise with an overlap during the transition and deduplicate by post ID.

### Stress the design

- **Worker crashes after writes.** Retries can repeat the fan-out job. Upserts on `(viewer_id, post_id)` prevent duplicate entries. Large jobs can be split into chunks with checkpoints so recovery avoids repeating all work.
- **A viewer unfollows someone.** Filtering must use relationship state fresh enough for the contract. A background cleanup can remove older entries without being on the correctness path.
- **Fan-out falls behind.** Track age of the oldest pending event and elapsed time from publish acknowledgment to visibility. Bound per-author work so one high-fan-out event cannot consume all capacity.
- **Cache failure shifts traffic to storage.** Limit concurrent fills, coalesce misses, and protect the origin with admission control. Preserve strict visibility rules if serving any cached data during degradation.
- **Read latency rises.** Compare hydrate span latency, number of candidate IDs examined per page, and read load by shard. These tell you whether to fix a slow store, excessive filtering, or skew.

## Practice designs

1. **Direct messaging.** Design text delivery and conversation history. Define message ordering within a conversation, offline catch-up, and the difference between sent, delivered, and read. How are client retries deduplicated after an acknowledgment is lost? [Worked design](messaging.md)
2. **Video uploads and playback.** Design resumable uploads followed by background encoding. Describe the metadata state machine, upload expiry, and what a client reads while processing is incomplete. [Worked design](video-pipeline.md)
3. **Notifications.** Serve in-app and push delivery with per-user preferences. Explain preference changes, provider failures, priority classes, and duplicate suppression.

## Quick revision

1. Why estimate feed opens and page requests separately?
2. Why can deletion correctness depend on the read path even if feed entries are removed in the background?
3. What changes if many viewers follow one author whose posts arrive in a burst?

<details>
<summary>Answers</summary>

1. One open can issue several requests. Backend load depends on page calls, hydration work, and cache behaviour.
2. Asynchronous cleanup leaves a window in which a timeline still references a deleted post. The serving path must enforce the visibility rule during that window.
3. Per-viewer writes can swamp the fan-out workers. Split jobs and isolate their capacity, or serve that author dynamically and merge on read. Check what the choice does to page latency and pagination.

</details>

## Further reading

- Compare the chronological exercise with candidate retrieval and ranking in a production feed. [Engineering at Meta, News Feed ranking](https://engineering.fb.com/2021/01/26/ml-applications/news-feed-ranking/)
- Study how a production social graph serves object and association queries. [TAO paper](https://www.usenix.org/conference/atc13/technical-sessions/presentation/bronson)
- Review the common building blocks and how they fail. [Distributed systems and reliability](../systems/distributed-systems.md)
