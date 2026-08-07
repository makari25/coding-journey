abstract class SuperClass{
    abstract void m(); // abstract method
}

class SubClass extends SuperClass {
    // implements the abstract method
    @Override
    void m() {
        System.out.println("Abstract method implemented in SubClass.");
    }
}

public class Abstractmeth{
    public static void main(String[] args) {
        SuperClass sc = new SubClass(); // Polymorphism
        sc.m(); // Calls the SubClass implementation
    }
}
