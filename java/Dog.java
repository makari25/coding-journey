// A simple Dog class to demonstrate object and class in Java
public class Dog {   
    // Instance variables
    int age;
    String color;
    void  setDog(int a, String c) {
        age = a;
        color = c;
    }
 // Method to print dog's details
    void printDog() {
        System.out.println("\nThis dog's age is " + age + " and color is " + color);
    }
    public static void main(String[] args) {
        // Creating two Dog objects
        Dog d1 = new Dog();
        @SuppressWarnings("unused")
        Dog d2 = new Dog();
        d1.setDog(10, "blue");
        d1.printDog();
    }
     
}
