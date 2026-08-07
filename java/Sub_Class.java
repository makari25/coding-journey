class Superclass {
    int age;

    Superclass() {
        // Default constructor
    }

    Superclass(int age) {
        this.age = age;
    }

    public void getAge() {
        System.out.println("The value of the variable named age in superclass is: " + age);
    }
}

// Subclass that calls superclass constructor
public class Sub_Class extends Superclass {
    Sub_Class(int age) {
        super(age);  // Call superclass constructor
    }

    public static void main(String[] args) {
        Sub_Class s = new Sub_Class(24);
        s.getAge();
    }
}
