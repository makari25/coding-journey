public class StaticNestedClass {
    static int x;

    public static int getX() {
        return x;
    }

    public static void setX(int x) {
        StaticNestedClass.x = x;
    }

    static class Nested_Demo {
        public void my_method() {
            System.out.println("\nThis is my nested class");
            x = 23; // Accessing static variable directly
        }
    }

    public static void main(String[] args) {
        StaticNestedClass.Nested_Demo nested = new StaticNestedClass.Nested_Demo();
        nested.my_method();

        // Optional: display updated x
        System.out.println("Updated value of x: " + StaticNestedClass.getX());
    }
}
