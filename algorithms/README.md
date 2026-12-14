# Data structures and algorithms

## Turn the problem into a contract

Ask what the input represents, what can repeat, what ordering matters, and how to report an empty or impossible result. For a string, decide whether an element means a byte or a Unicode code point. For a graph, decide whether edges are directed, weighted, or repeated. An example where these decisions change the answer is the quickest way to surface a misunderstanding.

Describe a straightforward correct solution first. Name the work it repeats, then choose a structure that removes that repetition. State an **invariant**, a fact that stays true after each iteration or recursive call. Use it to explain both why the code returns the right answer and why it terminates. Dry-run a normal case and a boundary case before finishing.

## Complexity and Go collections

Worst-case complexity describes the largest cost for inputs of a given size. Amortised complexity averages the cost across a sequence of operations, even when individual operations vary. Appending to a growing slice is a common amortised constant-time example. The occasional allocation and copy costs linear time in the number of existing elements. Auxiliary space counts temporary structures and recursive frames. State separately when you are excluding the returned output.

[Big O and complexity analysis](complexity.md) derives these bounds step by step, and the [Big O exercises](complexity-exercises.md) let you practise on unfamiliar examples.

| Structure | Typical cost | When to reach for it |
| --- | --- | --- |
| Slice | Index `O(1)`, scan `O(n)`, middle insert `O(n)` | Contiguous data, stacks, and ordered inputs |
| Hash map | Expected `O(1)` lookup, insert, and delete under typical hashing assumptions | Membership, counts, grouping, or recording earlier work |
| Linked list | `O(1)` to relink known adjacent nodes, `O(n)` to locate a position | Pointer manipulation or moving a known item within an ordered collection |
| Binary heap | Find min or max `O(1)`, push or pop `O(log n)`, heapify `O(n)` | Repeated priorities, merging sorted streams, and streaming top-k |
| Sorted slice | `O(log n)` search, `O(n)` insertion | Fast reads over already ordered data |
| Adjacency list | `O(V + E)` storage, traversal `O(V + E)` | Sparse graphs and dependency traversal |

In Go, `s[i:j]` shares the underlying array with `s`. A subsequent `append` may continue sharing that array or allocate another one. Copy your slice when the caller needs an independent snapshot. Use `value, ok := m[key]` when a missing key and a stored zero have different meanings. Go strings hold bytes, and ranging over a string yields a byte offset and a decoded rune. Convert to `[]rune` when the algorithm needs code-point indexing. User-perceived characters can span multiple runes. A queue can use a slice with an advancing head index. For a long-lived queue, reclaim discarded slots or use a ring buffer so consumed elements and unused storage can be released or reused. [Effective Go, data and allocation](https://go.dev/doc/effective_go#data)

## Linear scans, intervals, and search

**Hashing and prefixes.** The difference between two prefix sums gives the sum between them. To count subarrays summing to `k`, at each step add the number of earlier prefixes equal to `current - k`. Seed the empty prefix with count one. Query before inserting the current prefix to count only non-empty subarrays. This works with negative values because it relies on equality of sums.

**Two pointers and windows.** Opposing pointers work on sorted two-sum because moving the smaller value right is the only useful move when the sum is too small. A sliding window works when advancing a boundary restores a local condition, such as having no duplicate values. A sum-based shrink rule that relies on sums increasing as the window grows requires a non-negative input. If your window needs to remember the last index of each rune, update its left boundary with a maximum so old occurrences can never move it backwards.

**Sorted intervals.** Sort by start time, then extend the current end when a new interval overlaps. Pick a boundary convention before implementing it. With half-open intervals `[start, end)`, a meeting ending at `10` and one starting at `10` can use the same room. When the task asks for the number of rooms, track active end times in a min-heap or sweep arrival and departure events with the chosen tie rule.

**Binary search.** Search a monotone predicate over a domain. For lower bound, the predicate is `values[i] >= target`. With a half-open search range `[lo, hi)`, each comparison removes a chunk of indices. The returned index is the first match or `len(values)` when no value qualifies. Describe the invariant and test duplicate values and a target above the maximum.

## Traversal, dependencies, and enumerating choices

**Trees.** In pre-order, handle a node before its children. In in-order, handle it between its children, which yields sorted keys on a BST with a consistent duplicate policy. In post-order, return information from both children before handling their parent. To compute diameter in edges, return subtree height in nodes, using zero for a nil subtree. At each node the best path through that node has length `leftHeight + rightHeight` edges. A skewed tree uses `O(n)` call stack space with a recursive traversal.

**Graphs.** Use breadth-first search (BFS) for the fewest edges on an unweighted graph. A FIFO queue explores vertices in distance order. Mark each vertex discovered when enqueuing it. For a reachability or component problem, depth-first search (DFS) is also sufficient. For positive or zero edge weights, Dijkstra’s algorithm processes the smallest tentative distance first using a min-heap. Reject its shortest-path guarantee when negative weights are allowed.

**Topological order.** Store the count of incoming prerequisite edges per task. Start with tasks whose count is zero. When a task finishes, decrement the counts of its dependants. If tasks remain after the queue empties, the graph contains a cycle. This is `O(V + E)` with adjacency lists.

**Backtracking.** Enumerate partial choices recursively, prune impossible branches, and restore mutable state on return. To collect a slice used as a mutable path, copy it before storing the result. Otherwise, later recursion can overwrite previously stored answers. State the output cost explicitly. Listing every subset of `n` distinct elements can take `Θ(n × 2ⁿ)` when copying the contents of all subsets.

## Worked examples in Go and Java

The [Go](examples.go) and [Java](java/AlgorithmExamples.java) demos use the same inputs. Java’s prefix-sum counter uses a `HashMap<Long, Long>`, and its BFS uses an `ArrayDeque<Integer>` as a first-in, first-out queue.

For the prefix-sum example `2, -1, 2, 1` with target `3`, the cumulative sums including the empty prefix are `0, 2, 1, 3, 4`. At prefix `3`, the earlier `0` identifies `[2, -1, 2]`. At prefix `4`, the earlier `1` identifies `[2, 1]`. The hash map stores how many times each previous sum occurred, so repeated sums count the appropriate number of starting positions. The scan takes expected `O(n)` time and `O(n)` auxiliary space.

The lower-bound example searches `[1, 3, 3, 7]` for `3` and lands at index `1`. The BFS example uses two paths from node `0` to node `3`. Walking a path takes two hops either way, and marking on enqueue adds node `3` to the queue exactly once.

## Quick revision

1. How many non-empty subarrays of `[0, 0, 0]` sum to zero, and why does the order of the hash-map update matter?
2. How do you keep the three largest values in a stream without storing the whole stream?
3. When is a graph’s shortest path guaranteed by plain BFS?
4. Why does validating only each node’s immediate children fail for a BST?

<details>
<summary>Answers</summary>

1. Six. The empty prefix starts the count at one, and successive zeros contribute one, two, and three. Inserting the current prefix first would also count the empty range ending at that step.
2. Keep a min-heap of at most three values. Once full, replace the minimum only when the new value is greater. The smallest of the retained values is the threshold.
3. When all traversable edges have the same positive cost, including the unweighted case measured in hops. The FIFO queue processes vertices in non-decreasing hop distance.
4. A deeper descendant can violate an ancestor’s bound while satisfying its parent’s bound. Carry permitted lower and upper bounds down the tree, or verify that in-order traversal respects the required ordering.

</details>

## Further reading

- Strengthen runtime analysis, hashing, heaps, and graph traversal with lectures 2–4, 8–10, and 13–15. [MIT 6.006 lecture notes](https://ocw.mit.edu/courses/6-006-introduction-to-algorithms-fall-2011/pages/lecture-notes/)
- Compare array-based and linked lists, hash tables, binary heaps, and graph representations. [Open Data Structures](https://opendatastructures.org/)
- Apply the patterns and review your reasoning. [Coding exercises](exercises.md)
- Extend the toolkit with more decision patterns and Go examples. [More algorithms and when to use them](additional-patterns.md)
