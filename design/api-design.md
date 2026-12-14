# APIs and API design

An API is a contract between callers and a system. The contract defines which operations are available, what input they accept, what callers can depend on after success, and how they can recover from failure. Start with user actions and write down the outcomes. A task edit, for example, needs a rule for what happens when two teammates edit the same task or when a client loses the response.

## Choose the API shape

| Style | Where it fits | Design question to answer |
| --- | --- | --- |
| Resource-oriented HTTP | Clients read and change identifiable resources like tasks or projects | What does each method do, which status codes can it return, and can callers repeat it? |
| gRPC | Typed service-to-service calls, including streaming use cases | How do services evolve their message schema, handle deadlines, and respond to partial failures? |
| GraphQL | Clients need different projections of related data from one schema | How do you bound query cost and enforce permissions across fields and relationships? |
| Events and webhooks | Another system needs to react after a change | What delivery, retry, ordering, and duplicate-handling guarantees will subscribers get? |

An application can expose an HTTP resource API to its clients, use gRPC between services, and emit events when a transaction commits. Choose a style from the caller’s needs and the system’s ownership boundaries. [HTTP Semantics, RFC 9110](https://www.rfc-editor.org/rfc/rfc9110.html) · [gRPC core concepts](https://grpc.io/docs/what-is-grpc/core-concepts/) · [GraphQL documentation](https://graphql.org/learn/)

## Worked design: a workspace task API

Members can list and read tasks in a project. Editors can create tasks, change status, and assign tasks to a workspace member. A task belongs to exactly one project. Two concurrent edits to the same version should never silently overwrite one another. The API authorises requests against the caller’s current workspace membership. The [database model](../systems/data-modelling.md#example-1-projects-tasks-and-workspace-membership) shows how the project, membership, and version constraints are represented in storage.

Use `/v1/workspaces/{workspaceId}/projects/{projectId}/tasks` as the collection and append `/{taskId}` for one task.

| Operation | Contract |
| --- | --- |
| `GET` collection | Return tasks ordered newest first. Accept a status filter, bounded `limit`, and a continuation `cursor`. An empty collection is `200` with an empty `items` array. |
| `GET` item | Return the task representation and an `ETag` for this version. |
| `POST` collection | Create one task. This contract requires an `Idempotency-Key` scoped to the authenticated actor, workspace, and create operation. Return `201 Created`, the new task, and its URL in `Location`. |
| `PATCH` item | Apply a partial update atomically using JSON Merge Patch. Require `If-Match` with the task’s current version and return the updated task and a new `ETag`. |

`GET` is **safe** because the caller requests a read. `PUT` and `DELETE` are **idempotent** in their intended effects. For example, repeating a delete can produce a different status while the resource stays deleted. `PUT` commonly replaces the representation at a known URI. `PATCH` dispatches a partial change using the stated patch format, and its retry behaviour depends on that format and the contract. In JSON Merge Patch, an omitted field keeps its existing value, while `null` removes a field. This task API maps removal of `assigneeId` to an unassigned task and rejects removal of required fields such as `title`. [HTTP Semantics, RFC 9110](https://www.rfc-editor.org/rfc/rfc9110.html) · [PATCH Method, RFC 5789](https://www.rfc-editor.org/rfc/rfc5789.html) · [JSON Merge Patch, RFC 7396](https://www.rfc-editor.org/rfc/rfc7396.html)

### Make client retries safe

```http
POST /v1/workspaces/42/projects/7/tasks HTTP/1.1
Host: api.example.com
Authorization: Bearer <token>
Content-Type: application/json
Content-Length: 46
Idempotency-Key: 197c3d1b-7c20-4ae6-a977-a8056e79937e

{"title":"Write launch notes","assigneeId":17}
```

The server validates workspace and project access, then records the request key and the task creation in one transaction. It stores the outcome so a retry after a lost response can get the same `201 Created` and `Location`. Scope the key to the caller and include the target project in the request fingerprint. A retry with a different body or project under the same key returns `409 Conflict`. A unique constraint on the scoped key ensures simultaneous retries converge on one creation. Choose and document a retention window that covers expected retries. Recheck authorisation before serving a replay. [Google AIP-155, Request identification](https://google.aip.dev/155)

### Prevent lost updates

Suppose two clients both read task `281` with the tag `"task-281-v7"`. One marks it done while the other changes its title. They both send a conditional update.

```http
PATCH /v1/workspaces/42/projects/7/tasks/281 HTTP/1.1
Host: api.example.com
Authorization: Bearer <token>
Content-Type: application/merge-patch+json
Content-Length: 17
If-Match: "task-281-v7"

{"status":"done"}
```

The first update succeeds and advances the representation to `"task-281-v8"`. A later request with the old tag receives `412 Precondition Failed`. It can fetch the current task and let the caller reapply the change with the new tag. If the first request lost its response, the same conditional retry may get `412` because its own write advanced the version. The client can fetch the current state to check whether its intended change is present. If the product needs a definitive answer about that request, add a request identifier and replay semantics to the update as well. [HTTP Semantics, RFC 9110](https://www.rfc-editor.org/rfc/rfc9110.html)

### Make lists predictable

```http
GET /v1/workspaces/42/projects/7/tasks?status=open&limit=2 HTTP/1.1
Host: api.example.com
Authorization: Bearer <token>
```

```json
{
  "items": [
    {"id": 281, "title": "Write launch notes", "status": "open", "createdAt": "2026-12-14T10:00:00Z"},
    {"id": 280, "title": "Review release checklist", "status": "open", "createdAt": "2026-12-14T10:00:00Z"}
  ],
  "nextCursor": "opaque-token"
}
```

Order by `(created_at, task_id)` descending. Both rows can have the same timestamp, so the task ID supplies a tie-breaker. Bind the opaque cursor to the workspace, project, and status filter. Re-authorise each page. In this live list, tasks added above the cursor show up on refresh. A task whose status changes during paging can leave the filter or join it. If a stable snapshot is a requirement, design a snapshot mechanism explicitly. [Google AIP-158, Pagination](https://google.aip.dev/158)

### Return errors callers can act on

| Status | How the task API uses it |
| --- | --- |
| `400 Bad Request` | Malformed JSON or a cursor used with a different filter. |
| `401 Unauthorized` | Missing or invalid authentication credentials. |
| `403 Forbidden` | An authenticated member can see the task and lacks permission to edit it. |
| `404 Not Found` | The project or task is absent from the caller’s visible resources. |
| `409 Conflict` | The same create key is reused with a different request. |
| `412 Precondition Failed` | The supplied `If-Match` tag no longer matches the current representation. |
| `422 Unprocessable Content` | The body is understood but violates a rule, such as assigning the task to a user outside the workspace. |
| `428 Precondition Required` | A task edit omitted a required conditional header. |
| `429 Too Many Requests` | The caller exceeded a rate limit. Supply `Retry-After` when the server can give a useful delay. |

```http
HTTP/1.1 412 Precondition Failed
Content-Type: application/problem+json
Content-Length: 182

{
  "type": "https://api.example.com/problems/stale-task-version",
  "title": "Task version changed",
  "status": 412,
  "detail": "Fetch the task again before applying your edit."
}
```

Use the stable `type` and status for client decisions. Use the human-readable details for diagnostics. Check authentication, membership, and operation-level permissions on the server. Lookups should constrain the task to its project and workspace even when an ID is globally unique. [Problem Details, RFC 9457](https://www.rfc-editor.org/rfc/rfc9457.html) · [Additional HTTP Status Codes, RFC 6585](https://www.rfc-editor.org/rfc/rfc6585.html)

## Document and evolve the contract

An OpenAPI description can record methods, paths, parameters, request and response schemas, error outcomes, and examples. Tie the description to contract tests. For this API, test a successful create, a replay after a lost response, a repeated key with different input, two edits from the same version, a cursor with timestamp ties, and denied access across workspaces. For deployed clients, add optional fields carefully, preserve existing field meaning, and check exhaustive enum handling before introducing new status values. An additive change can still affect clients that assume the response model is closed. [OpenAPI Specification](https://spec.openapis.org/oas/latest.html)

## Quick revision

1. What is the difference between an `Idempotency-Key` and an `If-Match` tag?
2. Why does `status=open` belong in a cursor’s validated context?
3. How would you tell a client whether a task creation is still processing?

<details>
<summary>Answers</summary>

1. An idempotency key identifies a request so repeats can return the same outcome. `If-Match` makes a mutation conditional on the current representation still matching the caller’s version.
2. Changing the filter changes the result set. Reusing a position from a different filter can skip rows or produce surprising pagination. Bind the cursor to the query that produced it.
3. If creating the resource is synchronous, return `201` after committing it. For a longer operation, an API can accept the work with `202 Accepted` and supply a status resource that the caller can query for completion or failure.

</details>

## Further reading

- Apply the same contract thinking to offline actions and old clients. [Product architecture](product-architecture.md)
- Trace HTTP methods, caching, latency, and transport. [Networking and HTTP](../systems/networking.md)
- Work through the relational tables, index, and conditional update serving this API. [Database design and data modelling](../systems/data-modelling.md)
