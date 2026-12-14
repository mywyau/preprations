# Product architecture

## Start with the user journey and the contract

Identify the actor, the user action, the screen state before and after it, and who is allowed to see or change the underlying data. Translate each state transition into an API operation. Include transient states such as offline, pending, retrying, permission revoked, and expired cursor. Discuss how remote and local state converge when multiple clients act on the same data. Meta’s generalist guide describes product architecture in terms of APIs, data ownership, client-server behaviour, and product evolution. [Meta SWE Full Loop Interview Guide](https://d3no4ktch0fdq4.cloudfront.net/public/course/files/Meta_SWE_full_loop_guide.pdf)

For each endpoint, define caller identity, input validation, response shape, error handling, read consistency, and repeat-request behaviour. Use status codes consistently. `401` is for missing or invalid authentication, `403` is for a request the authenticated caller is forbidden to make, and `404` may be useful when the existence of the resource is itself private. A client-supplied object ID is a reference. The server still decides whether the caller can operate on that object. [HTTP Semantics, RFC 9110](https://www.rfc-editor.org/rfc/rfc9110.html)

The [API design chapter](api-design.md) works through a full task API with requests, response bodies, error codes, and concurrent edits.

## Worked design: private saved posts on mobile and web

**Scope.** An authenticated viewer saves or removes a visible post, and browses their saved list. The list is private, newest first, and shared across the viewer’s authenticated devices. If a post is removed or the viewer loses access to it, it should disappear on subsequent reads once the access change is acknowledged. Collection folders can come later.

| Request | Contract |
| --- | --- |
| `PUT /v1/me/saved-posts/{postId}` | Ensure the save exists. Verify that the caller can access the post. Preserve the original `savedAt` on repeated saves. Return `200` with the current save. |
| `DELETE /v1/me/saved-posts/{postId}` | Ensure the caller’s save is absent. Return `204` whether it was present or already absent. Let the viewer remove a save even if the post became unavailable. |
| `GET /v1/me/saved-posts?limit=20&cursor=…` | Return visible saved posts and an opaque continuation cursor when there are more candidates. Scope every request to the authenticated viewer. |

The save service owns a relation with unique key `(viewer_id, post_id)`, ordered for list reads by `(saved_at, post_id)` within each user. A uniqueness constraint lets simultaneous saves converge on one row. The posts service owns content and its access rules. The list API can fetch current visibility for a batch of saved IDs. Legacy saves can remain stored while hidden if the product permits them to reappear when access is restored. If the product promises erasure, define a separate deletion and retention process.

### Pagination and changes between requests

Use a stable descending order with a tie-breaker. The cursor holds the last examined sort key and can be bound to the viewer and filter, for example by signing the data. An opaque token is an API promise about how clients use it. A signature protects integrity, while encryption or server-side cursor state can protect sensitive data when necessary. Every page must revalidate the caller. When the scan budget is exhausted before filling a page, return a short page and a continuation token if candidates remain. [Google AIP-158, Pagination](https://google.aip.dev/158)

If the viewer saves a newer post while browsing page two, it may be above the cursor and will appear on refresh. A deleted post may disappear midway through pagination. The client can deduplicate by post ID across page merges. If the product requires a stable historical snapshot, use a snapshot-aware design with expiry and independently enforce current access rules before returning content. [Databases and storage](../systems/databases.md)

### Offline edits and retries

An optimistic client can show a save as soon as the viewer taps and keep a pending state until the server responds. If connectivity drops, retry the same intended mutation when connectivity returns. Within a device, serialize outstanding writes per post or replace queued intents with the newest desired state. Otherwise, an old retry can arrive after a newer opposite action and undo it. Across clients, define a conflict rule. A simple version accepts the last mutation committed by the server. If stale offline edits must be rejected, send an expected version with each write and resolve conflicts using the latest server state.

For a future endpoint that creates a new collection with `POST`, accept a request identifier. Bind it to the caller and request payload, store it transactionally with the result, and return the earlier response on retry. If a caller reuses that key with a different payload, report a conflict. Choose a retention window that covers the expected retries and document what happens after it expires. [Google AIP-155, Request identification](https://google.aip.dev/155)

### Evolve the API with deployed clients in mind

Suppose folders launch after old mobile clients are already installed. Keep `/v1/me/saved-posts` meaningful by defining it as the list of distinct saved posts. Add a folder-specific read API and expose new fields as optional where older clients tolerate unknown fields. Plan how writes from old clients interact with folder membership before launching. During an additive schema migration, deploy readers that handle both shapes, backfill in bounded batches, and verify counts before removing compatibility logic that is no longer needed. Test open, empty, loading, offline, expired-cursor, and revoked-access states with both client versions.

## Quick revision

1. Why preserve `savedAt` when a `PUT` is repeated?
2. Why can an idempotent save and an idempotent remove still produce the wrong final state when sent offline?
3. How should a page advance if ten candidates were examined and none can be shown?
4. Which component decides whether a saved item can still be displayed after the post owner changes permissions?

<details>
<summary>Answers</summary>

1. A lost response and retry should keep the same intended state. Changing `savedAt` would also change ordering and make ordinary retries visibly reorder the saved list.
2. Idempotence concerns repetition of one intent. Save and remove are different intents, and the delivery order can disagree with tap order.
3. Resume after the last examined candidate if the search can continue. Returning the old cursor would cause the next request to scan those same hidden candidates again.
4. The post visibility authority determines access. The saved-list service applies that decision using data fresh enough for the promised contract, then filters or hydrates the results.

</details>

## Further reading

- Study page-token validity and client behaviour. [Google AIP-158](https://google.aip.dev/158)
- Review request identifiers for deduplication and safe retries. [Google AIP-155](https://google.aip.dev/155)
- Review safe, idempotent, and conditional requests. [HTTP Semantics, RFC 9110](https://www.rfc-editor.org/rfc/rfc9110.html)
