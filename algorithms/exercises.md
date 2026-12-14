# Coding exercises

For each problem, describe the simplest correct approach, explain what your improved solution keeps true, and dry-run it on a boundary case. Use Go, Java, or another language you know well, and work in a plain editor when practising the classic interview format. Meta’s published guide gives roughly 40 minutes for two classic coding problems and places dynamic programming outside that format. Follow your recruiter’s guidance for your specific round. [Meta SWE Full Loop Interview Guide](https://d3no4ktch0fdq4.cloudfront.net/public/course/files/Meta_SWE_full_loop_guide.pdf)

## Arrays and strings

### Earliest repeated request

Given request IDs in arrival order, return the index of the first request whose ID has been seen before. Return `-1` if every request is unique. For `[9, 2, 7, 2, 9]`, return `3`.

<details>
<summary>Solution and follow-up</summary>

Scan left to right. Check a map-based set before inserting each ID. The set represents all earlier IDs, so the first hit is the answer. Time is expected `O(n)` and space is `O(n)`. Follow-up: a request counts as a duplicate only if the same ID appeared in the previous `k` positions. Track the most recent index per ID, or keep a bounded window and evict expired IDs.

</details>

### Longest unique text segment

Find the length, in Unicode code points, of the longest contiguous segment with no repeated code point. `abca🙂` gives `4`, from `bca🙂`.

<details>
<summary>Solution and follow-up</summary>

Keep a left boundary and the last code-point position of each value. At position `i`, advance `left` to `max(left, previous + 1)` if the value occurred before. Update its last position and the maximum window length. Time is linear in the input bytes and space is proportional to the number of distinct code points if you range over the string and maintain a separate code-point index. Try `abba` to catch the bug where an outdated index moves the window backwards.

</details>

## Search, stacks, and ordering

### First running build above a threshold

Build durations are sorted in non-decreasing order. Find the first duration at least `limit` or return `-1` when none qualifies. `[1, 4, 4, 8]` with limit `4` returns index `1`.

<details>
<summary>Solution and follow-up</summary>

Use lower bound, then map `len(durations)` to `-1`. Keep `[left, right)` as the range of unclassified indices and move `right` to `mid` when `durations[mid] >= limit`. Time is `O(log n)`, space `O(1)`. To count exact matches, subtract the first index with value `>= limit` from the first index with value `> limit`.

</details>

### Next taller bar

Given bar heights, give each bar’s distance to the next strictly taller bar on its right, or zero. `[6, 3, 3, 5, 7]` gives `[4, 2, 1, 1, 0]`.

<details>
<summary>Solution and follow-up</summary>

Maintain a stack of unresolved indices with non-increasing heights. When a taller bar arrives, pop smaller heights and fill their distances. Equal heights stay on the stack because the comparison is strict. Each index is pushed and popped at most once, so time and space are `O(n)`. Dry-run all equal heights and strictly decreasing heights.

</details>

### Peak meeting rooms

Each meeting is a positive-length half-open interval. Return the maximum number of simultaneous meetings. `[1,4)`, `[4,8)`, and `[2,5)` require two rooms.

<details>
<summary>Solution and follow-up</summary>

Sort start and end events together. Process departures before arrivals at the same time so the count models half-open intervals. Record the maximum active count. Sorting takes `O(n log n)` and storing events takes `O(n)`. To allocate room IDs as well, sort by start, keep active rooms in a min-heap ordered by end, and release rooms whose end is at most the next start time.

</details>

## Pointers, trees, and graphs

### Insert a chain without losing the tail

Given a non-nil node in a singly linked list and a separate, possibly empty chain with its first and last nodes supplied, splice the chain immediately after the given node. For `A → B → C` and `X → Y`, inserting after `B` gives `A → B → X → Y → C`.

<details>
<summary>Solution and follow-up</summary>

For a non-empty chain, set its last node’s next pointer to the original successor and then point the given node at the chain’s first node. Time and extra space are `O(1)` with both ends supplied. Ask what must change if the inserted chain shares nodes with the target list. The original contract keeps the lists disjoint and avoids introducing a cycle.

</details>

### Paths with a given sum

In a binary tree with signed integer values, count root-to-leaf paths summing to a target. For a root `3` with leaf children `-1` and `2`, target `2` gives one path. A nil tree has zero paths.

<details>
<summary>Solution and follow-up</summary>

DFS carries the remaining target down each edge. At a leaf, test whether the remaining target equals its value. Sum the counts returned by both children. Time is `O(n)` and stack space `O(h)` for height `h`. For paths starting at any ancestor and ending at any descendant, track prefix-sum counts along the current root-to-node path and remove each prefix when leaving that node.

</details>

### Dependency rollout

Given named services and prerequisite pairs, return a valid rollout order or report a cycle. The pairs `db → api` and `api → web` require `db` before `api` before `web`. Independently listed services still belong in the result.

<details>
<summary>Solution and follow-up</summary>

Use an indegree map seeded with every service. Store edges from prerequisites to dependants. Enqueue services at indegree zero and release their outgoing edges as they are processed. A short result signals a cycle. Time and space are `O(V + E)` with expected constant-time map operations. For lexicographically smallest valid output, replace the FIFO queue with a min-heap of ready services.

</details>

## Further practice

- Prefix sums and hashing with negative values. [Subarray Sum Equals K](https://leetcode.com/problems/subarray-sum-equals-k/)
- Sorted sweeps and boundary conventions. [Merge Intervals](https://leetcode.com/problems/merge-intervals/)
- Level-wise tree traversal. [Binary Tree Right Side View](https://leetcode.com/problems/binary-tree-right-side-view/)
- Dependency graphs and cycle detection. [Course Schedule](https://leetcode.com/problems/course-schedule/)
- Bounded heaps or selection. [K Closest Points to Origin](https://leetcode.com/problems/k-closest-points-to-origin/)
