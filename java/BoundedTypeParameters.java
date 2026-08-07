class A implements Comparable<A> {
    @Override
    public int compareTo(A arg0) {
        return 0; // all A instances are considered equal
    }
}

public class BoundedTypeParameters {

    // Updated generic constraint
    public static <T extends Comparable<? super T>> T maximum(T x, T y, T z) {
        T max = x;
        if (y.compareTo(max) > 0) {
            max = y;
        }
        if (z.compareTo(max) > 0) {
            max = z;
        }
        return max;
    }

    @SuppressWarnings("unused")
    public static void main(String args[]) {
        System.out.printf("Max of %d, %d and %d is %d\n\n",
                3, 4, 5, maximum(2, 3, 5));
        System.out.printf("Max of %.1f, %.1f and %.1f is %.1f\n\n",
                6.6, 8.8, 7.7, maximum(6.6, 8.8, 7.7));
        System.out.printf("Max of %s, %s and %s is %s\n\n",
                "pear", "apple", "orange", maximum("pear", "apple", "orange"));

        A a1 = new A();
        A a2 = new A();
        A a3 = new A();
        A result = maximum(a1, a2, a3);
        System.out.println("Max of A objects returned successfully.");
    }
}
