import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;
import java.util.PriorityQueue;

public final class PatternExamples {
    // Returns up to k values in increasing order without changing values.
    static int[] topK(int[] values, int k) {
        if (k <= 0 || values.length == 0) {
            return new int[0];
        }

        int limit = Math.min(k, values.length);
        List<Integer> firstValues = new ArrayList<>(limit);
        for (int i = 0; i < limit; i++) {
            firstValues.add(values[i]);
        }
        PriorityQueue<Integer> retained = new PriorityQueue<>(firstValues);

        for (int i = limit; i < values.length; i++) {
            int value = values[i];
            if (value > retained.element()) {
                retained.remove();
                retained.add(value);
            }
        }

        int[] result = new int[limit];
        for (int i = 0; i < result.length; i++) {
            result[i] = retained.remove();
        }
        return result;
    }

    // Vertices are numbered from zero through the vertex count minus one.
    static final class UnionFind {
        private final int[] parent;
        private final int[] size;

        UnionFind(int vertices) {
            parent = new int[vertices];
            size = new int[vertices];
            for (int vertex = 0; vertex < vertices; vertex++) {
                parent[vertex] = vertex;
                size[vertex] = 1;
            }
        }

        int find(int vertex) {
            while (vertex != parent[vertex]) {
                parent[vertex] = parent[parent[vertex]];
                vertex = parent[vertex];
            }
            return vertex;
        }

        // Reports whether the endpoints had been in distinct components.
        boolean join(int a, int b) {
            int rootA = find(a);
            int rootB = find(b);
            if (rootA == rootB) {
                return false;
            }
            if (size[rootA] < size[rootB]) {
                int smallerRoot = rootA;
                rootA = rootB;
                rootB = smallerRoot;
            }
            parent[rootB] = rootA;
            size[rootA] += size[rootB];
            return true;
        }
    }

    public static void main(String[] args) {
        int[] values = { 7, 1, 9, 7, 2, 8 };
        System.out.println("three largest: " + Arrays.toString(topK(values, 3)));
        UnionFind sets = new UnionFind(4);
        sets.join(0, 1);
        sets.join(1, 2);
        System.out.println("0 and 2 connected: " + (sets.find(0) == sets.find(2)));
        System.out.println("0 and 3 connected: " + (sets.find(0) == sets.find(3)));
    }
}
