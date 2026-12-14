# Big O and complexity analysis

Complexity describes how an algorithm’s cost grows with its input. In a coding interview, name what grows, count the expensive work, and explain the trade-off. For example, “For `n` request IDs, I do one scan with expected constant-time map operations, so the time is expected `O(n)`. In the worst case I store every distinct ID, so auxiliary space is `O(n)`.” This explains the answer and identifies the assumption it relies on. [MIT OpenCourseWare, Introduction to Algorithms](https://ocw.mit.edu/courses/6-006-introduction-to-algorithms-spring-2020/pages/lecture-notes/)

## The notation and what it measures

For sufficiently large `n`, `T(n) = O(g(n))` means `T(n)` is at most a constant multiple of `g(n)`. `Ω(g(n))` gives a lower bound, and `Θ(g(n))` gives matching upper and lower bounds. So `3n² + 10n + 200` is `Θ(n²)`: the quadratic term dominates as `n` grows. `O(n³)` is also a valid upper bound for that expression, but the tight bound explains the growth more precisely.

**Big O describes a bound on a function.** You choose the function first: worst-case time, expected time, worst-case auxiliary space, or another measure. Linear search has best-case time `Θ(1)` if the first element matches and worst-case time `Θ(n)` if the match is last or absent. Under a model where the target is always present and uniformly located, it checks `(n + 1)/2` elements on average, so average time is also `Θ(n)`.

Choose variables that match the input. For a graph, `V` is the vertex count and `E` the edge count. For two slices that can have different lengths, write `n` and `m`. For a string in Go, identify whether `n` counts bytes or decoded code points. An operation on a fixed-width `int` is typically counted as constant time in interview analysis. Copying an arbitrary-length string or comparing two strings with a long common prefix can take time proportional to the number of bytes involved.

| Growth | Common source | Effect of doubling `n` |
| --- | --- | --- |
| `Θ(1)` | Indexing a slice | Same asymptotic work |
| `Θ(log n)` | Repeatedly halving the search range | Adds one step for base 2 |
| `Θ(n)` | Visiting each record once | About twice the work |
| `Θ(n log n)` | Merge sort | Slightly more than twice the work |
| `Θ(n²)` | Comparing all pairs | About four times the work |
| `Θ(2ⁿ)` | One include/exclude choice per item | Squares the exponential term |
| `Θ(n!)` | One leaf per permutation | The number of possibilities grows very fast |

The base of a logarithm changes the result by a constant factor, so `O(log₂ n)` and `O(log₁₀ n)` have the same growth. `log₂(1,000,000)` is about 20, which is a useful way to compare halving a range with scanning a million elements. Constant factors and memory locality still matter for actual performance, especially with small inputs or expensive comparisons.

## Count loops from their bounds

### Add sequential work and keep independent sizes

Two scans over the same `n` elements give `n + n = 2n`, so `Θ(n)`. One scan over `n` elements and another over `m` elements give `Θ(n + m)`. If you compare every element in the first slice to every element in the second, you do `n × m` comparisons. That is `Θ(nm)` assuming the comparisons themselves cost constant time.

### Sum the work in a dependent inner loop

```go
for i := 0; i < n; i++ {
    for j := i + 1; j < n; j++ {
        visit(i, j)
    }
}
```

The first input element has `n − 1` later partners, the second has `n − 2`, and the last has none. The total is `n(n − 1)/2`, which is `Θ(n²)`. In a different nested loop where the outer index doubles and the inner loop always visits exactly `n` items, there are about `log₂ n` outer iterations at `n` visits each, giving `Θ(n log n)`. If the inner work is proportional to the doubling index itself, the sum is `1 + 2 + 4 + … < 2n`, giving `Θ(n)`.

### Track how far a pointer can move in total

```go
left := 0
for right := 0; right < len(values); right++ {
    add(values[right])
    for invalid() {
        remove(values[left])
        left++
    }
}
```

Assume every empty window is valid and that `add`, `remove`, and `invalid` take constant time. The right pointer advances `n` times. The left pointer starts at zero, never moves backwards, and advances at most `n` times over the whole run. Total time is `Θ(n)` even if a single iteration removes many elements. If the window state uses a hash map, call the time expected linear under typical hashing assumptions. If `invalid()` scans the entire window, include that scan cost too.

### Explain a logarithm by writing the remaining size

Binary search repeatedly halves a range. After `k` iterations it contains at most about `n / 2ᵏ` entries. Solving `n / 2ᵏ ≤ 1` yields `k ≥ log₂ n`. An iterative binary search uses `O(1)` auxiliary space. A recursive implementation typically keeps `O(log n)` frames. A loop that subtracts a fixed amount each step still takes linear time, because it removes a constant number of items instead of a fixed fraction.

## Count calls and stack depth separately

| Example | Time derivation | Auxiliary space |
| --- | --- | --- |
| DFS on an `n`-node tree | Each node is visited once, so `Θ(n)`. | `O(h)` recursive frames for tree height `h`. A skewed tree can have `h = Θ(n)`. |
| BFS on a graph | Initialising state costs `Θ(V)`, and scanning all adjacency lists in a full traversal costs `Θ(E)`. | `O(V)` for the queue and visited state, excluding the input graph. |
| Merge sort | Two half-size calls and `Θ(n)` merge work. Each of `Θ(log n)` levels combines `Θ(n)` elements in total. | `O(n)` for a reusable merge buffer, plus `O(log n)` frames. |
| Backtracking over subsets | Two choices per item give `2ⁿ` leaves and `Θ(2ⁿ)` total calls with constant local work. | `O(n)` for the current path and frames. Copying and retaining all subsets adds `Θ(n2ⁿ)` time and output space. |

For merge sort, write `T(n) = 2T(n/2) + Θ(n)`. On level `i`, there are `2ⁱ` calls of size about `n/2ⁱ`. Multiplying gives `Θ(n)` work at each level. The stack holds a single path of nested calls when children run sequentially. Adding every call’s stack frame over the entire run would count frames that are never alive together.

In graph analysis, representation matters. Adjacency-list traversal spends time on the edges it examines. With an adjacency matrix, finding neighbours of one vertex scans `V` cells, so visiting all vertices this way costs `Θ(V²)`. When you build the adjacency list from an edge list inside your solution, include its `O(V + E)` storage in your accounting. For an undirected adjacency list, an edge appears twice, which changes the constant factor.

## Worst-case, expected, amortised, and output-sensitive

- **Worst-case** counts the most work over inputs of a given size. A naïve quicksort that consistently chooses an extreme pivot has worst-case time `Θ(n²)` because it processes subproblems of sizes `n − 1`, `n − 2`, and so on.
- **Expected** time depends on a random model. Randomised quicksort has expected `Θ(n log n)` time with an appropriate partition scheme and distinct keys. Standard hash-table analyses assume suitable hashing. When keys are strings, separately account for their length if hashing or equality dominates.
- **Amortised** analysis spreads occasional costly steps across a whole sequence without assuming random inputs. For a dynamic array that grows geometrically, successive copies total at most a geometric sum such as `1 + 2 + 4 + … < 2n` across `n` appends. An append that grows the array can take `Θ(n)` on its own, while the sequence costs `Θ(n)` total. This is the model behind the usual amortised `O(1)` slice-append assumption. Use the actual capacity behaviour if the task constrains allocation.
- **Output-sensitive** bounds include the size of the result. Returning `k` matches takes at least `Ω(k)` to write them. Returning all subsets requires copying `n2ⁿ⁻¹` elements in total because each element appears in half of the subsets.

## Go operations that can change your answer

| Operation | What to count |
| --- | --- |
| `view := values[i:j]` | Constant time to form a slice view. The view shares the backing array and can keep that array alive. |
| `copy(dst, src)` | Linear in the number of elements copied for fixed-size elements. |
| `[]rune(text)` | Time proportional to bytes decoded and space proportional to the resulting rune count. |
| `result += piece` in a loop | When each iteration rebuilds a longer string, sum the sizes of the intermediate strings. Growing by one byte per iteration can cost `Θ(n²)` total. |
| `container/heap` push or pop | `O(log k)` for a heap of size `k`, assuming constant-time comparison and swaps. Heapifying an existing slice is `O(k)`. |
| Sorting by a computed key | Include key computation and comparison cost. If computing a key is expensive, consider computing it once per element and storing it. |

For example, scan `n` numbers and keep the `k` greatest in a min-heap. After filling the heap, each number needs a comparison against the current minimum and can trigger a replacement. Worst-case time is `O(n log(k + 1))` for `1 ≤ k ≤ n` and auxiliary space is `O(k)`. If the output must be sorted, account for sorting or popping the retained values in order. The heap is useful when `k` is small or the input arrives as a stream. [Go `container/heap`](https://pkg.go.dev/container/heap) · [Effective Go, slices](https://go.dev/doc/effective_go#slices)

## Say it in an interview

1. Name the sizes and what counts as one operation.
2. Identify the dominant phase, loop total, or recursion cost.
3. State the time bound and which case or assumption it describes.
4. Count peak live memory, including a stack, queue, or heap. State how you count output and whether you mutate the input.
5. Connect the result to the constraints. With `n = 100,000`, a pairwise scan has about five billion comparisons. Sorting plus a linear scan changes the growth to `O(n log n)` and may be practical if it preserves the required semantics.

## Further practice

- Derive bounds from code and check each worked answer. [Big O exercises](complexity-exercises.md)
- Study algorithmic models and analysis of sorting, heaps, and graph search. [MIT 6.006 lecture notes](https://ocw.mit.edu/courses/6-006-introduction-to-algorithms-spring-2020/pages/lecture-notes/)
