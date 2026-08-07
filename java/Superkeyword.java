class Super_class {
    int num = 20;

    public void display() {
        System.out.println("This is the display method of superclass");
    }
}

public class Superkeyword extends Super_class {
    int num = 10;

    @Override
    public void display() {
        System.out.println("This is the display method of subclass");
    }

    public void my_method() {
        // Calls subclass display()
        this.display();
        // Calls superclass display()
        super.display();

        System.out.println("Value of the variable named num in subclass: " + this.num);
        System.out.println("Value of the variable named num in superclass: " + super.num);
    }

    public static void main(String args[]) {
        Superkeyword obj = new Superkeyword();
        obj.my_method();
    }
}
