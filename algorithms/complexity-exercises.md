# Big O exercises with worked answers

For each exercise, identify input sizes, derive the time bound, and state peak auxiliary space. Treat `visit` as constant-time and consider the cost of producing output separately. See [Big O and complexity analysis](complexity.md) for the derivations behind the exercises.

## 1. A nested loop with growing work

```go
for step := 1; step < n; step *= 2 {
    for j := 0; j < step; j++ {
        visit(j)
    }
}
```

Assume the arithmetic stays within the integer range. What is the total number of visits when `n = 100` and how does it grow?

<details>
<summary>Worked answer</summary>

The visit counts are `1 + 2 + 4 + 8 + 16 + 32 + 64 = 127`. For `n ≥ 2`, if the last step is `p`, then `n/2 ≤ p < n` and the sum is `2p − 1`. So time is `Θ(n)` and auxiliary space is `O(1)`. If the inner loop ran to `n` on every step, time would be `Θ(n log n)`.

</details>

## 2. Search two inputs

Given two sorted slices of lengths `n` and `m`, determine whether they share an element. What are the time and space bounds for a two-pointer scan? How does the choice change if `n = 10` and `m = 10,000,000`?

<details>
<summary>Worked answer</summary>

Advance the pointer at the smaller current value. Every step advances a pointer or returns, so the worst case is `Θ(n + m)` time for nonempty inputs and `O(1)` auxiliary space. When one input is tiny, binary search the large slice for each element in the smaller one. This gives `O(n log(m + 1))` time and `O(1)` auxiliary space with iterative binary search if `n` is the smaller size. Here it takes roughly a few hundred comparison steps.

</details>

## 3. Hidden work inside a sorting comparator

Sort `n` filenames by a derived key. Computing the key scans a filename of length at most `L`, and comparing two precomputed keys takes constant time. A sort uses `O(n log n)` comparisons. What happens if each comparison recomputes both keys?

<details>
<summary>Worked answer</summary>

The bound becomes `O(n L log n)` because comparison can now take `O(L)`. Computing a fixed-size key once per filename and then sorting costs `O(nL + n log n)` time and `O(n)` extra storage for the keys, in addition to the sorting implementation’s own workspace.

</details>

## 4. A branching recursion

```go
func walk(depth int) {
    if depth == 0 {
        return
    }
    walk(depth - 1)
    walk(depth - 1)
}
```

For depth `d ≥ 0`, how many calls occur and how many are live at once?

<details>
<summary>Worked answer</summary>

There are `1 + 2 + … + 2ᵈ = 2ᵈ⁺¹ − 1` calls. Time is `Θ(2ᵈ)`. The calls run in sequence, with each frame waiting for one child at a time. Maximum depth is `d + 1` frames, giving `Θ(d + 1)` peak stack space.

</details>

## 5. Tree traversal space

Compare recursive DFS and BFS on a balanced binary tree and on a tree with a single child at each node. Both traverse every node and return a count.

<details>
<summary>Worked answer</summary>

Both take `Θ(n)` time. Recursive DFS uses `O(h)` frames, which is `O(log n)` in the balanced tree and `O(n)` in a chain. BFS uses `O(w)` queued nodes, where `w` is the maximum level width, assuming the queue reuses or releases consumed storage. A complete binary tree can have `Θ(n)` nodes on the last level. The chain has width one. A Go slice queue with an ever-increasing head index can still allocate `O(n)` backing storage over the run. A ring buffer can realise the width bound.

</details>

## 6. BFS on a disconnected graph

You start BFS at one vertex. The graph has `V` vertices and `E` edges. You reach `R` vertices and scan `A` adjacency entries. The implementation first initialises a distance slice of length `V`. What is the tight time bound?

<details>
<summary>Worked answer</summary>

`Θ(V + R + A)`, which simplifies to `Θ(V + A)` because `R ≤ V`. If you initialise visited state lazily in a map, expected traversal time can be `Θ(R + A)` under typical hashing assumptions. The standard `O(V + E)` upper bound works for either representation with adjacency lists. Undirected adjacency entries can count an edge twice.

</details>

## 7. Streamed top-k

For a stream of `n` values, maintain a heap of at most `k` values, with `1 ≤ k ≤ n`. Give the time and space when all values arrive in increasing order. Then say what changes if the first `k` values are already the greatest and no later value qualifies.

<details>
<summary>Worked answer</summary>

With increasing values, every arrival after the first `k` must replace the minimum. Using linear-time heap construction for the first `k`, the time is `O(k + (n − k) log(k + 1))` and space is `O(k)`. If no later item qualifies, there is only a constant-time threshold comparison per arrival, so total time is `Θ(n)` with the same `O(k)` space. Returning the retained values in sorted order adds `O(k log(k + 1))` time.

</details>

## 8. Returning all results

Return every non-empty contiguous range of `n` inputs as a pair of indices. Then change the contract to return an independent slice containing each range’s values. How do the bounds change?

<details>
<summary>Worked answer</summary>

There are `n(n + 1)/2` distinct ranges, so emitting index pairs takes `Θ(n²)` time and output space. With independent slices, a length-`ℓ` range occurs `n − ℓ + 1` times. The total number of copied elements is the sum of `ℓ(n − ℓ + 1)` over lengths `1` through `n`, equal to `n(n + 1)(n + 2)/6`. Time and output space are now `Θ(n³)`. Auxiliary space excluding the collected result depends on the implementation and can be constant when each range is copied directly into its final slice.

</details>
