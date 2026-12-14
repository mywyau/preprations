# Databases and storage

## Model the data around invariants and queries

A **primary key** identifies a row. A **foreign key** ties an identifier to a row in another table. A **unique constraint** protects a rule such as one saved item per viewer and post. Constraints enforce these rules even if writes come from multiple processes or code paths. Write down the queries before choosing a schema. Which requests filter by owner, sort by time, or join related rows? Which updates need to succeed together?

Normalising stores each fact in a single authoritative place. An order row can hold a customer ID, while the customer’s current email lives on the customer record. Denormalising can shorten a read path or preserve a historical snapshot, for instance the email address to which an invoice was sent. When you keep copies, specify the source of truth and when copies are expected to converge. Duplicating live permissions into a stale view can be a serious product bug.

Relational databases are a strong default when your data has constraints and updates span multiple rows. A key-value store can be a good fit for direct lookups under a known key, and an object store fits large blobs such as images or videos. A search index can serve text and relevance queries as a derived representation. For each store, identify the queries it serves, the guarantees you rely on, and how data is rebuilt or repaired. [PostgreSQL tutorial](https://www.postgresql.org/docs/current/tutorial.html)

[Database design and data modelling](data-modelling.md) applies these ideas to three worked schemas and shows how the choices affect the queries, constraints, and derived data.

## Indexes and pagination

An index trades storage and write work for faster queries. A B-tree maintains ordered keys and can serve equality, range, and ordered scans. The order of columns in a composite index influences which access patterns are efficient. Start from a concrete query, then check the actual plan with `EXPLAIN`. A planner may choose a sequential scan when a query reads a large part of the table. A join can multiply result rows, and a predicate in `WHERE` on the nullable side of a `LEFT JOIN` can drop the rows that would otherwise have been preserved. [PostgreSQL, Introduction to indexes](https://www.postgresql.org/docs/current/indexes-intro.html)

Consider a list of saved posts ordered by the time they were saved. Use a second key to break ties. The example assumes that `saved_at` and `post_id` are non-null and that the pair uniquely orders items within a viewer’s collection.

```sql
CREATE INDEX saved_posts_viewer_order
    ON saved_posts (viewer_id, saved_at DESC, post_id DESC);

SELECT post_id, saved_at
FROM saved_posts
WHERE viewer_id = $1
  AND (saved_at, post_id) < ($2, $3)
ORDER BY saved_at DESC, post_id DESC
LIMIT 20;
```

The first page omits the tuple comparison. For the next page, `$2` and `$3` are the final row’s keys from the previous page. With equal timestamps, a smaller `post_id` sorts later. A matching index lets the engine seek near the cursor, then scan the following rows. Offset pagination can require scanning and skipping an increasing number of rows, and a newly inserted row before the current offset can shift later pages. Cursor pagination still requires a product decision about changes between page requests. See [Product architecture](../design/product-architecture.md).

## Transactions and concurrency

**Atomicity** groups changes into an all-or-nothing unit. **Consistency** means committed changes preserve the system’s data rules when the schema and transaction logic enforce them. **Isolation** governs what concurrent transactions can see or affect. **Durability** is the guarantee about committed state surviving failures within the system’s stated configuration and failure model.

Consider stock with one unit left. Two clients both read `remaining = 1` and then both write `remaining = 0`. Both can believe they reserved the unit. Express the check as part of the write and inspect whether it affected a row. If writing a reservation row as well, perform both changes in one transaction.

```sql
UPDATE inventory
SET remaining = remaining - 1
WHERE sku = $1 AND remaining > 0
RETURNING remaining;
```

Under PostgreSQL’s Read Committed isolation, each statement sees a snapshot for that statement, and a concurrent update to the target row can cause the `UPDATE` to wait and recheck its condition. In this example, one update returns a row, and the second returns none after the first commits. Multi-row business rules require additional care. Two transactions can read the same snapshot, change different rows, and together break a rule such as keeping one on-call person assigned. Common approaches include locking a shared row representing the invariant or using serializable isolation and retrying the entire transaction on a serialization error. Database isolation levels vary in implementation. [PostgreSQL, Transaction Isolation](https://www.postgresql.org/docs/current/transaction-iso.html)

## From commit to recovery

A write-ahead log records changes before the affected data pages are flushed, allowing recovery to redo committed work. Indexes and materialised views increase write cost and can amplify storage. Replicas can support reads or failover, while backups protect against errors such as accidental deletion that may replicate quickly. A recovery point objective (RPO) states how much data loss is acceptable. A recovery time objective (RTO) states how quickly the service should return. Restore exercises test whether backups and procedures meet those objectives.

## Quick revision

1. Why add `post_id` to the pagination cursor if the records already have timestamps?
2. What does a unique constraint give you when two processes save the same post concurrently?
3. Why can a query skip an available index and still be making a good choice?
4. Why is a replica an incomplete backup strategy?

<details>
<summary>Answers</summary>

1. Multiple records can share a timestamp. The second key gives a deterministic boundary so the next page can find the remaining rows with that timestamp.
2. The database can atomically enforce at most one row for the key regardless of timing. The API can then treat the existing row as the desired result or surface a conflict, depending on the contract.
3. If the query reads much of the table, scanning it sequentially may involve less work than following many index references to fetch matching rows.
4. An erroneous delete or bad migration can be replicated. A recoverable backup supplies an independent historical recovery point.

</details>

## Further reading

- Review joins, aggregates, and transactions. [PostgreSQL tutorial](https://www.postgresql.org/docs/current/tutorial.html)
- Read how the same query can observe different snapshots and what changes at higher isolation levels. [PostgreSQL, Transaction Isolation](https://www.postgresql.org/docs/current/transaction-iso.html)
- Go deeper into storage engines, replication, and transactional trade-offs. This book is optional. [Designing Data-Intensive Applications, second edition](https://www.oreilly.com/library/view/designing-data-intensive/9781098119058/)
