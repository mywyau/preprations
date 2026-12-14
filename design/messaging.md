# Worked system design: direct messaging

Design a service with one-to-one and small group text conversations, persistent history, and offline catch-up. Use a sequence number per conversation. A sender can see that a message is pending, stored, delivered to a recipient device, or read. These are different product events with different sources of truth.

## Scope and estimates

Assume 2 million daily users each send 30 messages. That is 60 million messages/day, about 700 writes/sec on average and 3,500/sec at a 5× peak. At 500 bytes of stored payload per message, 30 days of hot history take about 900 GB before replication. Three copies take 2.7 TB before indexes or backups. If a message has two other recipients on average, with 1.5 subscribed devices each, all online, the peak delivery path would handle about 10,500 recipient-device events/sec before sender-device sync. Count sockets separately. Concurrent connections are driven by users online at once and devices per user.

Confirm who can join a group, whether new members can see older messages, and how removals affect current subscriptions. Assume an acknowledged send means a durable write in the serving region, and online delivery normally follows soon after. Treat attachments, global failover, and end-to-end encryption as follow-up requirements for this exercise, since each changes the design substantially.

## API and data ownership

| Operation | Meaning |
| --- | --- |
| `POST /conversations/{id}/messages` | Append a message with a `clientMessageId` generated once by the sending client. Return the stable message ID and sequence number. |
| `GET /conversations/{id}/messages?afterSeq=…` | Return a bounded page of allowed messages after a known position. Use a separate before-cursor for paging towards older history. |
| `PUT /conversations/{id}/read-state` | Advance the viewer’s read cursor to the greatest visible sequence they have read. |
| Persistent connection | Push live updates, with authorisation on subscriptions and reconciliation against history when needed. |

Use `(conversation_id, seq)` as the history key and shard by conversation. The send path verifies membership and assigns the next sequence within the conversation’s authority. A unique constraint on `(conversation_id, sender_id, client_message_id)` lets the sender safely retry. Verify the stored payload matches if an identifier is reused. A small-group version can lock the conversation row while assigning the sequence and persisting the message and an outbox record in one transaction. Update membership and authorise sends with a consistent ordering rule so the commit establishes whether a send happened before or after removal.

## Trace send, receive, and reconnect

1. The client renders the text as pending and sends it with a stable client message ID. On timeout it retries the same ID. If the first transaction committed, the server returns the existing message and sequence, allowing the client to reconcile the optimistic row.
2. The message store and outbox commit together. That commit is the acknowledgment boundary. A relay publishes the event and can retry. The live delivery service routes to eligible connected recipients and their devices. Delivery handlers deduplicate by message ID. A device acknowledgment can represent receipt or durable local storage, provided the product specifies which.
3. A device reconnects with its last synced position. To avoid a gap between fetching history and subscribing, subscribe and buffer incoming events, capture a safe high-water mark from the authoritative history, and fetch through that mark. Deduplicate overlaps. After catch-up, process buffered events beyond the mark. Recheck access on reconnect and enforce membership changes on existing subscriptions.
4. If live events arrive out of order, use sequence numbers to restore local order and reconcile gaps against the message API. Some positions can be intentionally invisible or removed. The server should return an authoritative continuation position even if filtering leaves a page short, so a client can make progress without guessing which missing position will appear later.

### Work through a failure

The sender submits `clientMessageId = abc`. The server stores sequence `42`, but the network drops the HTTP response. The recipient gets two delivery events after the relay retries. The sender’s retry gets the existing sequence `42`. The recipient displays one row using the stable server ID. If the recipient previously had sequence `40`, it can request continuation from `40` and reconcile `41` and `42` according to the visibility contract. A read acknowledgment for `41` arriving after one for `42` must leave the cursor at `42`.

## Scale and observe what users experience

- **Hot conversations.** Per-conversation serialisation bounds write throughput. Sharding by conversation distributes independent groups. For a large broadcast, reconsider group limits, write sequencing, and how recipients pull updates. A larger shard count cannot spread writes for a single conversation under the same ordering scheme.
- **Connection server fails.** Clients reconnect with jitter and fetch missed updates. Track reconnect rate and catch-up volume so a routing incident cannot immediately overload the history tier.
- **Delivery lag rises.** Separate durable-send p99, time from commit to device receipt, oldest pending outbox age, and gap recovery rate. Each points at a different part of the path.
- **Access changes.** Version membership or use authoritative checks at delivery and reads according to the promised revocation semantics. Reconcile live subscriptions after removal, including long-lived connections and multiple devices.

## Quick revision

1. Why shard by conversation instead of by sender for the stated history query?
2. What if commit succeeded and the sender timed out before receiving its response?
3. Why keep the durable record when the service already uses a persistent client connection?

<details>
<summary>Answers</summary>

1. Conversation ordering and history reads use the same key, so one conversation’s entries can be served without cross-shard merging. The trade-off is a potential hotspot for one busy group.
2. Retry with the same client ID. The unique key permits retrieval of the earlier message and sequence without appending a duplicate.
3. Clients disconnect and delivery can be delayed or repeated. The durable history provides an authoritative source for catch-up and reconciliation.

</details>

## Further reading

- Compare the exercise with a historical production approach to syncing clients and storage. [Engineering at Meta, Building Mobile-First Infrastructure for Messenger](https://engineering.fb.com/2014/10/09/production-engineering/building-mobile-first-infrastructure-for-messenger/)
- Review event delivery, the transactional outbox, and duplicate handling. [Distributed systems and reliability](../systems/distributed-systems.md)
