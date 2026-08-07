// Demonstrating use of 'final' modifier in Java

// Superclass with a final method
class Vehicle {
}

// Subclass cannot override fun() because it's final in Vehicle
class Car extends Vehicle {
    // Trying to override this method would cause a compile error
    // void fun() { }  ❌ Not allowed
}

public class FinalDemo {
    // final instance variable
    final int value = 50;

    // final static constant values
    public static final int BOXWIDTH = 6;
    static final String TITLE = "Manager";

    // Method trying to change a final variable - causes an error
    public void changeValue() {
        // value = 22; ❌ Not allowed, will cause compile error
        System.out.println("Cannot change final variable 'value'");
    }

    public static void main(String[] args) {
        FinalDemo demo = new FinalDemo();
        demo.changeValue();

        // Output constants
        System.out.println("BOXWIDTH: " + FinalDemo.BOXWIDTH);
        System.out.println("TITLE: " + FinalDemo.TITLE);
    }

    public int getValue() {
        return value;
    }
}
