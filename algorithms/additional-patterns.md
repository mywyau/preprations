# More algorithms and when to use them

For Meta-style generalist interviews, first get comfortable choosing and explaining patterns you can combine under time pressure. Extend your practice with sorting and greedy scans, linked-list pointers, heaps, monotonic stacks, graph traversal, and binary search on an answer. Add tries, union-find, and weighted shortest paths once the core patterns feel familiar. Meta’s published generalist guide recommends broad practice and places dynamic programming outside the classic coding round it describes. Use your role-specific prep material to confirm the format. [Meta SWE Full Loop Interview Guide](https://d3no4ktch0fdq4.cloudfront.net/public/course/files/Meta_SWE_full_loop_guide.pdf)

| If the problem asks for… | Try… | Property to check |
| --- | --- | --- |
| The most compatible intervals | Sorting and a greedy scan | Picking the earliest finish frees the resource as soon as possible |
| The smallest value that meets a constraint | Binary search over the answers | Feasible remains feasible as the value increases |
| Earlier or later elements that clear a threshold | Monotonic stack | Each displaced entry has just found the answer or has become irrelevant |
| A changing set of largest values | Bounded min-heap | Its root is the smallest of the values being kept |
| Nearest source on an unweighted graph | Multi-source BFS | Distances increase one edge at a time from the whole set of sources |
| Connectivity as edges are added | Union-find | The graph is undirected and connectivity only merges |
| Cheapest paths with different non-negative edge weights | Dijkstra | Extending a path cannot lower its cost |
| Repeated prefix queries | Trie | Traversing one symbol at a time narrows the matching words |

## Sorting, greedy choices, and monotone searches

**Sorting.** Practise selecting a comparison and explaining ties. In a sweep of half-open intervals, process departures before arrivals at the same timestamp. Know how merge sort splits and merges and why a bad quicksort pivot can create quadratic time. In Go, `slices.Sort` sorts ordered elements, while `slices.SortStableFunc` preserves the input order of elements the comparator considers equal. For fixed-width integers, counting sort can be useful when the value range `R` is small, giving `O(n + R)` time and a count array of size `R`. [Go `slices` package](https://pkg.go.dev/slices) · [MIT 6.006 lecture notes](https://ocw.mit.edu/courses/6-006-introduction-to-algorithms-spring-2020/pages/lecture-notes/)

**Greedy interval selection.** Given unweighted intervals `[1,5)`, `[2,3)`, `[3,4)`, and `[4,6)`, choose the earliest-finishing compatible interval each time. This picks the last three intervals. To prove optimality, take an optimal schedule. Replace its first interval with the earliest-finishing interval. Every later interval still fits because the replacement ends no later. Repeating this argument proves the remaining selections. If intervals have different rewards, earliest finish alone can fail. Change the first interval’s reward to 100 and the other rewards to 1 to see why.

**First feasible answer.** You have ordered shipment weights `[2, 3, 1, 4]` and at most two trips. Keep order and minimise capacity. Try a capacity by greedily starting a new trip when the next item would exceed it. At capacity `4`, the groups `[2]`, `[3, 1]`, and `[4]` take three trips. At `5`, `[2, 3]` and `[1, 4]` fit in two. The smallest feasible capacity is `5`, because smaller capacities either cannot hold item `4` or exceed the trip count. The search interval is `[max(weight), sum(weight)]`. With a nonempty input of positive weights and at least one trip, there is a feasible answer, and the cost is `O(n log(sum − max + 2))` time and `O(1)` extra space.

## Heaps, stacks, and pointers

**Top-k.** Keep a min-heap of the `k` greatest items seen so far. Fill it, then replace its root if the next value exceeds the root. Values outside the heap can never displace a larger member. The [Go example](patterns/main.go) uses `container/heap` and the [Java example](java/PatternExamples.java) uses `PriorityQueue<Integer>`. For merging `k` sorted streams, store the next unconsumed item from each stream in a heap and advance only the stream you pop. With `N` total items, the heap has at most `k` items and the merge costs `O(N log(k + 1))` after setup. [Go `container/heap`](https://pkg.go.dev/container/heap)

**Monotonic stack.** For the next strictly greater element to the right, scan left to right and keep pending indices in non-increasing order of value. Pop smaller entries when a larger value arrives. Each index is pushed once and popped at most once, so time is `O(n)`. Be explicit about strict vs inclusive comparisons and test a row of equal values.

**Fast and slow pointers.** To detect a linked-list cycle, advance one pointer by one and the other by two. If there is a cycle, once both are inside, the fast pointer gains one position per step relative to the slow one and must catch it. With no cycle, the fast pointer eventually reaches nil. This uses `O(n)` time and `O(1)` space. A related `O(1)`-space technique reverses a list by holding the current node’s successor before rewriting its next pointer. Draw the links for the empty list, one node, and the first two steps on a longer list.

## Graph and prefix tools

**Multi-source BFS.** To find the distance from every cell to the nearest charger in a grid, enqueue all chargers with distance zero. Explore adjacent passable cells from that combined queue. The first time a cell is reached, the distance is shortest from any charger because the queue processes smaller distances first. This takes `O(rows × columns)` time and space when each cell has at most four neighbours. Decide how to label cells unreachable from all chargers.

**Dijkstra.** Maintain the best known distance to each vertex. Pop the vertex with smallest tentative distance and relax each outgoing edge. With non-negative weights, another route through a farther vertex cannot later improve a distance already settled. In `A → B (10)`, `A → C (1)`, `C → B (2)`, the initial tentative distance to `B` is 10, and visiting `C` lowers it to 3. An implementation without decrease-key can push a new `(3, B)` entry and skip the stale `(10, B)` when it is popped. Each successful relaxation adds at most one entry, so this implementation uses `O(V + E log(E + 1))` time and `O(V + E)` auxiliary space with adjacency lists. [MIT 6.006, Dijkstra’s Algorithm](https://ocw.mit.edu/courses/6-006-introduction-to-algorithms-spring-2020/d819e7f4568aced8d5b59e03db6c7b67_MIT6_006S20_lec13.pdf)

**Union-find.** Start with every vertex in its own set. A find follows parent pointers to the root. A union merges two roots by attaching the smaller set under the larger root. Path compression shortens future finds by updating intermediate parent pointers. In both demos, merging `(0, 1)` then `(1, 2)` makes `0` and `2` share a root. Removing links can split a component, which the basic structure cannot represent. With both optimisations, operations have near-constant amortised time, commonly expressed as `O(α(V))` per operation, and storage is `O(V)`. [Princeton algorithms lectures, Union-Find](https://algs4.cs.princeton.edu/lectures/keynote/00Intro%2B15UnionFind-2x2.pdf#page=18)

**Trie.** Store one edge per symbol and mark terminal word nodes. Inserting `art` and `artist` shares the path `a → r → t`. Looking up `ar` finds a valid prefix, while exact lookup checks the terminal flag. With constant expected child-map lookups, searching a prefix of length `L` takes expected `O(L)` time. Listing completions also needs work to visit matching descendants and produce the answers. Define whether keys are bytes or runes. For static dictionaries, a sorted word list and a binary search for the lower bound of a prefix can also serve prefix queries.

## Quick revision

1. A scheduling prompt changes from “maximise completed jobs” to “maximise reward.” What part of the earliest-finish proof stops working?
2. Why should you search a capacity threshold with binary search instead of choosing the midpoint by trial and then changing direction heuristically?
3. How do you find the first added edge that closes an undirected cycle?
4. A graph edge cost may be negative. What should you do before applying Dijkstra?

<details>
<summary>Answers</summary>

1. The exchange can reduce the total reward. The proof preserved feasibility and the number of intervals, which was enough for the original objective.
2. A capacity that fits within the trip budget stays feasible at every greater capacity. Use that monotone condition to discard one half consistently and return the first feasible value, testing the boundary.
3. Check whether both endpoints already have the same union-find root before merging. If they do, there is already a path between them, so adding that edge closes a cycle under the given graph’s edge rules.
4. Confirm the graph model and select a method that supports negative weights. Bellman–Ford can handle them and detect negative cycles reachable from the source. On a DAG, topological relaxation also handles negative edges. [MIT 6.006 lecture notes](https://ocw.mit.edu/courses/6-006-introduction-to-algorithms-spring-2020/pages/lecture-notes/)

</details>
