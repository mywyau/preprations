# Networking and HTTP

## Trace a request from URL to application

For a new HTTPS connection, the client parses the URL and resolves its hostname. DNS maps names to records, such as IPv4 and IPv6 addresses. The client usually asks a recursive resolver, which might answer from cache or consult the DNS hierarchy. An entry’s time to live (TTL) governs how long it can be cached. DNS can steer callers to a regional endpoint, but a change takes effect unevenly while existing answers expire.

IP routes packets between hosts. A transport protocol gives applications useful communication semantics. **TCP** gives two endpoints an ordered, reliable byte stream. It retransmits lost data and uses flow control to respect receiver capacity and congestion control to limit pressure on the network. The stream has no inherent message boundaries. **UDP** carries individual datagrams. Delivery, order, and retries are handled by applications or protocols built above it. QUIC implements a transport over UDP, and HTTP/3 runs over QUIC. [Computer Networking: Principles, Protocols and Practice](https://sites.uclouvain.be/CNP3/1st/html/) · [MDN, Overview of HTTP](https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/Overview)

**TLS** protects data in transit and lets the client authenticate the server through certificate validation. HTTP then defines messages and semantics including methods, headers, status codes, and representation bodies. A load balancer may terminate TLS and use a separate connection upstream. It can be configured to route by health, host, path, or other request information. Connection reuse reduces handshake cost. HTTP/2 can multiplex streams on one connection, while packet loss can still stall that TCP connection. QUIC can make progress on other streams when a packet carrying data for one stream is lost, subject to shared congestion control and any dependencies between streams. [MDN, Overview of HTTP](https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/Overview)

## HTTP semantics and caches

Design `GET` as a safe method for retrieving a representation. Idempotence means repeating the same request has the same intended server effect, even when responses differ. An initial `DELETE` may return `204`, and a repeated delete may return `404`. `POST` can create repeated effects. To make retries safe for a create operation, associate a client-generated request identifier with the write and its result. When the connection breaks after the server committed, the caller can retry with the same identifier. See the [product architecture chapter](../design/product-architecture.md) for a worked contract. [HTTP Semantics, RFC 9110](https://www.rfc-editor.org/rfc/rfc9110.html)

An HTTP cache stores a response under a key that can include the URL and request headers selected by `Vary`. `Cache-Control` defines policy such as freshness duration and whether shared caches can store the response. An ETag is a representation validator. On revalidation, a client can send `If-None-Match` and use its stored response body if the server returns `304`. A content delivery network (CDN) places copies close to readers and reduces origin load. For private responses, the visibility policy must prevent unapproved sharing across viewers. A cache key based only on a URL can be unsafe when two viewers receive different data at that URL. [MDN, HTTP caching](https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/Caching)

## Timeout budgets and diagnosis

Give each external call a deadline within the caller’s remaining time. If the client has a 400 ms deadline and two sequential calls typically take 90 ms and 110 ms at p95, still account for connection setup, queues, response encoding, and variability. The sum of component percentiles cannot directly establish the same end-to-end percentile. Measure the whole request path. Add retries only when the operation is safe to retry, time remains, and the downstream service can tolerate the load. Exponential backoff with jitter spreads retries over time. [AWS Builders’ Library](https://aws.amazon.com/builders-library/timeouts-retries-and-backoff-with-jitter/)

Suppose p99 rose from 180 ms to 850 ms after a deploy, while the median stayed flat. Break requests down by region, endpoint, and cache hit or miss. In traces, look at DNS, connection establishment, TLS, time to first byte, and response transfer where available. Inspect server-side queue time and upstream spans. If the affected requests are cache misses clustered on one shard, a likely next check is shard saturation and key distribution. If failures end before an application request exists, inspect connection and TLS stages. Choose an observation that would disprove your leading hypothesis before making a change.

## Quick revision

1. Why might some clients keep connecting to an old region after a DNS change?
2. A client times out on `POST /orders`. What state can the server be in, and what makes a retry safe?
3. What does `304 Not Modified` save, and what work still needs to happen?
4. Where would you check first if TLS connects quickly, time to first byte is slow, and trace spans show long waits before handlers start?

<details>
<summary>Answers</summary>

1. The old DNS answer may still be cached. Existing connections may also be reused without resolving the name again.
2. The server may have received no request, be processing it, or already have committed an order. Bind a stable request ID to the caller and request payload and persist the deduplication state with the order.
3. It avoids transferring the response body again. The revalidation request and any work required to evaluate the validator still happen.
4. Inspect admission queues, worker-pool utilisation, and the source of any backlog. The wait before handler entry is the observed part of the slow path.

</details>

## Further reading

- Read the transport and application-layer chapters, especially reliable transport and DNS. [Computer Networking: Principles, Protocols and Practice](https://sites.uclouvain.be/CNP3/1st/html/)
- Review safe and idempotent methods and conditional requests. [HTTP Semantics, RFC 9110](https://www.rfc-editor.org/rfc/rfc9110.html)
- Explore how retry budgets and jitter protect a struggling service. [Timeouts, retries, and backoff with jitter](https://aws.amazon.com/builders-library/timeouts-retries-and-backoff-with-jitter/)
