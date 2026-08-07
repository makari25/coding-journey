class SuperClass {
    void m() {
        System.out.println("SuperClass implementation of method m()");
    }
}

class SubClass extends SuperClass {
    @Override
    void m() {
        System.out.println("\nSubClass implementation of method m()");
    }
}

public class SubClassimplementation{
    public static void main(String[] args) {
        SuperClass sc = new SubClass();
        sc.m(); // Output: SubClass implementation of method m()
    }
}
