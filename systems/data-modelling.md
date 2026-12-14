# Database design and data modelling

Data modelling starts with the facts a system needs to remember and the rules it must enforce. A **conceptual model** names the entities and relationships. A **logical model** gives them attributes, keys, and constraints. A **physical design** chooses indexes, partitioning, storage, and any derived views based on how callers read and write the data.

## A process you can use in an interview

1. **Write the access patterns.** Identify the read and write operations, filters, sort order, and the largest result a caller can request. “List open tasks in a project, newest first” is specific enough to design an index for it.
2. **Draw cardinality and ownership.** A project has many tasks. A user can belong to many workspaces, and each workspace can have many users. Use a junction table when the relationship has its own facts, such as a membership role.
3. **State the invariants.** For example, a task’s assignee must belong to its workspace, one directed follow can exist per pair, and an order’s stored purchase price survives a catalogue price change.
4. **Choose keys and enforce the invariants.** Use primary keys, foreign keys, unique constraints, and row checks where they fit. Use a transaction and an explicit concurrency rule when a change spans rows or its validity depends on another write.
5. **Work through physical trade-offs.** Propose indexes from the query and inspect `EXPLAIN` on representative data. Add a derived model when the read path earns the extra write, storage, and consistency work. [PostgreSQL, Constraints](https://www.postgresql.org/docs/current/ddl-constraints.html) · [PostgreSQL, Multicolumn Indexes](https://www.postgresql.org/docs/current/indexes-multicolumn.html)

## Example 1: projects, tasks, and workspace membership

This serves the [workspace task API](../design/api-design.md#worked-design-a-workspace-task-api). A workspace owns projects. A project owns tasks. A task can have one optional assignee who must be a member of the same workspace. The application assigns the example IDs.

```sql
CREATE TABLE app_users (
    id BIGINT PRIMARY KEY,
    display_name TEXT NOT NULL
);

CREATE TABLE workspaces (
    id BIGINT PRIMARY KEY,
    name TEXT NOT NULL
);

CREATE TABLE workspace_members (
    workspace_id BIGINT NOT NULL REFERENCES workspaces (id),
    user_id BIGINT NOT NULL REFERENCES app_users (id),
    role TEXT NOT NULL CHECK (role IN ('viewer', 'editor')),
    PRIMARY KEY (workspace_id, user_id)
);

CREATE TABLE projects (
    workspace_id BIGINT NOT NULL REFERENCES workspaces (id),
    id BIGINT NOT NULL,
    name TEXT NOT NULL,
    PRIMARY KEY (workspace_id, id)
);

CREATE TABLE tasks (
    workspace_id BIGINT NOT NULL,
    project_id BIGINT NOT NULL,
    id BIGINT NOT NULL,
    title TEXT NOT NULL CHECK (char_length(trim(title)) > 0),
    status TEXT NOT NULL DEFAULT 'open'
        CHECK (status IN ('open', 'in_progress', 'done')),
    assignee_id BIGINT,
    version BIGINT NOT NULL DEFAULT 1 CHECK (version > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (workspace_id, id),
    FOREIGN KEY (workspace_id, project_id) REFERENCES projects (workspace_id, id),
    FOREIGN KEY (workspace_id, assignee_id) REFERENCES workspace_members (workspace_id, user_id)
);
```

The composite foreign key on the project rejects a task that names a project from another workspace. The assignee key permits a null assignee and rejects a non-null user ID without a matching membership. With these default deletion rules, removing a member who still has assigned tasks will fail. If the product should unassign those tasks and then remove the membership, do both in one transaction and test simultaneous assignments. The service also authorises reads and writes against the authenticated actor. Data integrity constraints and caller authorisation enforce different rules. [PostgreSQL, Foreign Keys](https://www.postgresql.org/docs/current/ddl-constraints.html#DDL-CONSTRAINTS-FK)

### Serve the list with a matching index

```sql
CREATE INDEX tasks_project_status_order
    ON tasks (workspace_id, project_id, status, created_at DESC, id DESC);

SELECT id, title, status, assignee_id, created_at
FROM tasks
WHERE workspace_id = $1
  AND project_id = $2
  AND status = $3
  AND (created_at, id) < ($4, $5)
ORDER BY created_at DESC, id DESC
LIMIT $6;
```

Parameters `$4` and `$5` are the timestamp and ID from the last returned row from the previous page. Omit the tuple predicate for the first page. Put the equality filters before the ordering keys so the database can seek into one workspace, project, and status, then scan in the requested order. If unfiltered lists are common, consider a separate index on `(workspace_id, project_id, created_at DESC, id DESC)` to serve that order across statuses. Both index choices add update work. Measure query frequency and plans before adding the second index. [PostgreSQL, Multicolumn Indexes](https://www.postgresql.org/docs/current/indexes-multicolumn.html) · [PostgreSQL, Row Comparisons](https://www.postgresql.org/docs/current/functions-comparisons.html)

### Enforce a conditional update

```sql
UPDATE tasks
SET status = $5, version = version + 1
WHERE workspace_id = $1
  AND project_id = $2
  AND id = $3
  AND version = $4
RETURNING id, title, status, assignee_id, version, created_at;
```

Check the caller’s permission and translate the supplied task tag to the expected version. The version predicate and increment run together. If two writers present version `7`, only one can update that version. A zero-row result can also mean the task is absent, so classify `404` and `412` using an authorised read. If the policy requires membership revocation to serialise with an edit, check and lock the membership row in the same transaction, and make revocation use the same locking boundary. [PostgreSQL, Transaction Isolation](https://www.postgresql.org/docs/current/transaction-iso.html) · [PostgreSQL, Explicit Locking](https://www.postgresql.org/docs/current/explicit-locking.html)

For create retries, add an idempotency record keyed by `(workspace_id, actor_id, request_key)` for this create operation. Store the target and payload fingerprint and enough information to replay the original response. Claim the unique key, write the new task, and record its outcome in one transaction. A separate cache write after commit leaves a window in which a retry can create a second task.

## Example 2: orders and historical prices

An order has many lines. A product can appear in many orders. The line is the relationship between them and carries facts that belong to the purchase, such as quantity, charged price, and the product name that appeared on the receipt. Keep the current catalogue product separate so changing its price or display name does not change historical invoices.

```sql
CREATE TABLE products (
    id BIGINT PRIMARY KEY,
    name TEXT NOT NULL,
    current_price_minor BIGINT NOT NULL CHECK (current_price_minor >= 0),
    currency TEXT NOT NULL
);

CREATE TABLE orders (
    id BIGINT PRIMARY KEY,
    customer_id BIGINT NOT NULL REFERENCES app_users (id),
    currency TEXT NOT NULL,
    placed_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE order_lines (
    order_id BIGINT NOT NULL REFERENCES orders (id),
    line_number INTEGER NOT NULL CHECK (line_number > 0),
    product_id BIGINT NOT NULL REFERENCES products (id),
    product_name_at_purchase TEXT NOT NULL,
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    unit_price_minor BIGINT NOT NULL CHECK (unit_price_minor >= 0),
    PRIMARY KEY (order_id, line_number)
);

SELECT order_id, SUM(CAST(quantity AS NUMERIC) * unit_price_minor) AS subtotal_minor
FROM order_lines
WHERE order_id = $1
GROUP BY order_id;
```

In this simplified model, one currency applies to every line in an order. Validate the quoted currency when creating the order, and copy the accepted price and name into each line in the same transaction as the order. Integer minor units give exact arithmetic for amounts expressed in that currency’s smallest unit. The query computes the subtotal before shipping, tax, or discounts. If a product can be removed from the catalogue while past orders need it, archive its product row or design a snapshot that survives hard deletion. The example foreign key deliberately requires the referenced product row to exist.

The primary key uses a line number because one order can contain the same product twice with different terms, such as different discounts. If the product rule allows only one line per product, enforce a separate unique constraint on `(order_id, product_id)`.

## Example 3: social follows and a derived read model

Following is directed. If user A follows user B, B has a follower, and A follows another account. Using one row per edge lets the authoritative model answer membership and list both sides of the relationship.

```sql
CREATE TABLE follows (
    follower_id BIGINT NOT NULL REFERENCES app_users (id),
    followee_id BIGINT NOT NULL REFERENCES app_users (id),
    followed_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CHECK (follower_id <> followee_id),
    PRIMARY KEY (follower_id, followee_id)
);

CREATE INDEX follows_by_followee ON follows (followee_id, follower_id);
```

The primary key supports “does A follow B?” and “who does A follow?” when the sort order can follow the key. The reverse index serves “who follows B?” If the interface sorts by follow time, add that time and a tie-breaker to the index for the direction it queries. In every case, describe the query before selecting the index.

For a profile badge showing a very popular account’s follower count, counting the edge rows on each read can be expensive. Maintain a derived `follower_count` record per account, or keep shard-level counts and combine them for hot accounts. Publish follow changes with a transactional outbox. When consumer delivery can repeat, deduplicate events and apply follow/unfollow changes in order for each edge, or use a versioned projection that ignores superseded events. Rebuild or reconcile the projection from authoritative edges when drift occurs. The count can be slightly stale under the product contract. An access check should use an authoritative relationship lookup when stale permission would violate the product’s rules. [Distributed systems and reliability](distributed-systems.md)

## Decide when to embed or reference

In a document store, embedding bounded order lines with an order fits a read pattern that always retrieves a receipt as one unit. Referencing separately helps when collections can grow without a practical bound or records change independently. A relational design models shared facts and joins between them directly. A derived document or key-value projection can still serve a common read. For each duplicate copy, name what owns the fact, which updates are allowed to lag, and how you repair a stale or missing projection.

## Quick revision

1. Why does `tasks.project_id` alone give you less protection than the composite foreign key?
2. Why keep both `created_at` and `id` in the task cursor?
3. Why would a receipt query avoid joining to `products.current_price_minor`?
4. When would you add an index for listing tasks without a status filter?
5. Why may the follower count and the current edge table disagree, and what do you use for permission decisions?

<details>
<summary>Answers</summary>

1. A project ID alone cannot enforce that the project and task refer to the same workspace. In this schema the project ID is scoped to the workspace and both IDs identify the parent.
2. Multiple tasks can share a timestamp. `id` gives a deterministic boundary so the next page can include lower IDs with the same timestamp.
3. The catalogue price can change. The order line is the record of the price the customer accepted.
4. Consider it if that query is frequent and plans show the status-leading index cannot efficiently supply the combined ordering. Balance the read improvement against added storage and write cost.
5. Projection events can lag or be retried. Use the authoritative edge or a read path whose consistency meets the permission contract.

</details>

## Further reading

- Study key choices, constraints, and how foreign keys enforce relational integrity. [PostgreSQL, Constraints](https://www.postgresql.org/docs/current/ddl-constraints.html)
- Review isolation and concurrent updates. [PostgreSQL, Transaction Isolation](https://www.postgresql.org/docs/current/transaction-iso.html)
- Go deeper into the foundations of indexes, transactions, and storage. [Databases and storage](databases.md)
