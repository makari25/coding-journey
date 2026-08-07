public class ThisKeyword {
    int num = 10;

    public ThisKeyword() {
        System.out.println("\n");
        System.out.println("Example on Keyword this");
    }

    ThisKeyword(int num) {
        this(); // Calls the default constructor
        this.num = num; // Refers to the instance variable
    }

    public void greet() {
        System.out.println("Welcome to the real fucking quantum mechanics");
    }

    public void print() {
        int num = 20;
        System.out.println("Local variable num is: " + num);
        System.out.println("Instance variable num is: " + this.num);
        this.greet();
    }

    public static void main(String[] args) {
        ThisKeyword obj1 = new ThisKeyword();
        obj1.print();
    }
}
