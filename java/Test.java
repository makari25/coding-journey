public class Test {
    // Method to calculate and print puppy's age
    public void pupAge() {
        int age = 0;  // local variable
        age = age + 7;
        System.out.println("Puppy's age is: " + age);
    }

    public static void main(String[] args) {
        Test test = new Test();  // Create object of Test
        test.pupAge();           // Call method
    }
}
