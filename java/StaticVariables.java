// Demonstrates use of static variables and constants in Java
public class StaticVariables {
    // Static variable shared by all instances
    private static double salary;

    // Static constant
    public static final String DEPARTMENT = "Zoology Department";

    public static void main(String[] args) {
        // Assign value to static variable
        salary = 10000;
        System.out.println(DEPARTMENT + " average salary: " + salary);

        
        Employee e1 = new Employee();
        Employee e2 = new Employee();

        // Update salary using one object
        e1.salary = 9999;

        // Access salary using another object — still reflects the same shared value
        System.out.println(DEPARTMENT + " average salary: " + e2.salary);
    }
}

class Employee {
    public double salary;
}
