public class MethodInnerClass {
    void my_method() {
        int num = 23;
        
        class MethodInner_Demo {
            public void print() {
                System.out.println("\nThis is method inner class");
                // Optionally use 'num' if needed
                System.out.println("Value of num is: " + num);
            }
        }

        MethodInner_Demo inner = new MethodInner_Demo();
        inner.print();
    }

    public static void main(String[] args) {
        MethodInnerClass outer = new MethodInnerClass();
        outer.my_method();
    }
}
