# Worked system design: video uploads and playback

Design upload and on-demand playback of short videos. The uploader can resume an interrupted upload, see its processing state, and share a link once the asset is ready. Playback should start quickly even on slower connections. Live streaming and recommendations are separate design questions.

## Size ingestion, processing, and playback separately

Assume 50,000 uploads/day averaging 60 MB each. That is 3 TB/day of raw ingress, or about 35 MB/s on average. If users play 5 million videos/day and watch an average of 8 MB of encoded data per play, outgoing payload reaches 40 TB/day, about 463 MB/s or 3.7 Gbit/s on average. At a 4× playback peak, that is about 15 Gbit/s. If CDN caches serve 95% of playback **bytes** at that peak, the origin serves roughly 0.75 Gbit/s of payload before overhead and misses during context changes. This is why edge delivery matters even when uploads fit comfortably within the application’s API tier.

At a 5× upload peak, 50,000 uploads/day becomes roughly 2.9 clips/sec. If each clip occupies one encoding slot for 30 seconds on average, about 87 slots are busy in steady state at that rate. Establish whether work per clip depends on duration, format, or output count. Measure per-stage queue age because extra capacity matters most where the pipeline stalls. [Capacity estimation](capacity-estimation.md)

## Upload and processing path

1. The API authorises `POST /videos`, allocates a video ID, stores an `uploading` record, and issues a short-lived upload capability tied to that asset. The client sends the bytes to object storage. An upload session records the committed offset or parts so a client can resume after a connection drops. Restrict the upload’s scope and validate size, expected ownership, and completion at the service boundary. [Google Cloud Storage, Resumable Uploads](https://docs.cloud.google.com/storage/docs/performing-resumable-uploads)
2. The service confirms the complete source object, then moves metadata to `processing` and records a pending job in a transactional outbox. Workers claim jobs with a lease, prepare thumbnails, and encode playback renditions with different bitrates or resolutions. Use a stable job key that includes the asset version and encoding profile so retries target the same logical work.
3. Write finished outputs under versioned object keys or into isolated attempt paths. Publish the manifest only when the selected playable set exists and the current job still owns that version. A conditional metadata update prevents a slow retry from changing a newer publish or restoring a deleted asset. The UI can show `uploading`, `processing`, `ready`, or `failed`, with the documented retry or replace action.

The metadata database answers ownership, access, processing state, and which rendition version is current. The object store holds source files, thumbnails, manifests, and segments. Keeping the upload’s byte stream off the API servers reduces their bandwidth and memory demands while preserving an authenticated control path.

## Read path and product trade-offs

The player requests playable metadata, then fetches a manifest and video segments through a CDN. Adaptive bitrate playback lets the client switch among encoded renditions based on available throughput and buffering. Low-bitrate output can make an asset playable earlier while richer renditions continue processing if the product supports that state. Use immutable, versioned segment keys for cache efficiency. Private playback needs an authenticated manifest and a delivery policy for segments, such as short-lived access tokens with visibility enforced at the edge. Describe which revocation delay the product promises and how that affects cached delivery. [Engineering at Meta, How Facebook encodes your videos](https://engineering.fb.com/2021/04/05/video-engineering/how-facebook-encodes-your-videos/)

### Work through a failure

An encoder writes its 360p segments and crashes before publishing readiness. The next worker retries the job and checks which outputs can be reused under the same version and profile. It verifies the manifest’s required segments, then conditionally marks that rendition ready. If the owner deleted the asset while processing was in flight, the state update must fail. Pending or orphaned objects can be collected later according to retention rules. The serving path must already enforce the deletion or access policy while cleanup runs.

| Problem | What to observe and decide |
| --- | --- |
| Encoding jobs take longer | Track oldest queued age and time from completed upload to first playable rendition. Split work by content size or priority if expensive jobs block smaller ones. |
| A popular video goes viral | Track origin bytes, cache hit ratio by bytes, and rebuffering. Coalesce origin fills and prewarm if traffic is predictable. |
| Playback takes too long to start | Trace manifest latency, time to first segment, and decode startup separately. Try smaller initial segments or a lower starting bitrate and measure the effect. |
| Users abandon partial uploads | Expire sessions and reclaim uncommitted parts. Distinguish abandoned uploads from active sessions in metrics. |

## Quick revision

1. What breaks when an encoding job reports success before every required segment is visible to the player?
2. Why measure CDN hit rate by bytes as well as request count?
3. An upload times out at 40 MB of a 60 MB file. What does the client need to know before resuming?

<details>
<summary>Answers</summary>

1. The player can see ready metadata yet fail to fetch parts of the advertised rendition. Verify the selected output set before publishing its manifest or state pointer.
2. A cache can serve many small requests and still miss expensive large segments. The byte hit rate directly informs origin bandwidth estimates.
3. Ask the upload service which byte offset or parts were durably accepted. The client’s sent-byte count may differ from the server’s committed position.

</details>

## Further reading

- Compare file size, quality, playback support, and compute cost. [Engineering at Meta, How Meta brought AV1 to Reels](https://engineering.fb.com/2023/02/21/video-engineering/av1-codec-facebook-instagram-reels/)
- Review deadlines, transport, and edge caching. [Networking and HTTP](../systems/networking.md)
