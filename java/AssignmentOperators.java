public class AssignmentOperators {
    public static void main(String args[]) {
        @SuppressWarnings("unused")
        int a, b, c;

        a = 10;
        b = 15;
        c = 30; // initializing c with some value

        c /= a;
        System.out.println("c /= a = " + c);

        c %= a;
        System.out.println("c %= a = " + c);

        c <<= 2;
        System.out.println("c <<= 2 = " + c);

        c >>= 2;
        System.out.println("c >>= 2 = " + c);

        c >>= a;
        System.out.println("c >>= a = " + c);

        c ^= a;
        System.out.println("c ^= a = " + c);

        c |= a;
        System.out.println("c |= a = " + c);
    }
}
