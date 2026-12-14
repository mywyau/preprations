import java.util.ArrayDeque;
import java.util.Arrays;
import java.util.Deque;
import java.util.HashMap;
import java.util.Map;

public final class AlgorithmExamples {

    static int lowerBound(int[] values, int target) {
        int left = 0;
        int right = values.length;

        while (left < right) {
            int middle = left + (right - left) / 2;
            if (values[middle] < target) {
                left = middle + 1;
            } else {
                right = middle;
            }
        }

        return left;
    }

    // Prefix sums, their differences from target, and the result must fit in long.
    static long countSubarrays(long[] values, long target) {
        
        Map<Long, Long> seen = new HashMap<>();
        seen.put(0L, 1L);

        long prefix = 0;
        long count = 0;
        for (long value : values) {
            prefix += value;
            count += seen.getOrDefault(prefix - target, 0L);
            seen.merge(prefix, 1L, Long::sum);
        }
        return count;
    }

    // Each row lists the outgoing neighbours of one node. Unreachable nodes have distance -1.
    static int[] hopDistances(int[][] graph, int start) {
        if (start < 0 || start >= graph.length) {
            return new int[0];
        }

        int[] distances = new int[graph.length];
        Arrays.fill(distances, -1);
        distances[start] = 0;

        Deque<Integer> queue = new ArrayDeque<>();
        queue.addLast(start);
        while (!queue.isEmpty()) {
            int node = queue.removeFirst();
            for (int neighbour : graph[node]) {
                if (distances[neighbour] == -1) {
                    distances[neighbour] = distances[node] + 1;
                    queue.addLast(neighbour);
                }
            }
        }
        return distances;
    }

    public static void main(String[] args) {
        System.out.println("lower bound: " + lowerBound(new int[]{1, 3, 3, 7}, 3));
        System.out.println("subarrays: " + countSubarrays(new long[]{2, -1, 2, 1}, 3));
        int[][] graph = {{1, 2}, {3}, {3}, {}, {}};
        System.out.println("hop distances: " + Arrays.toString(hopDistances(graph, 0)));
    }
}
