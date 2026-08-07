// Employee class demonstrating constructor, encapsulation, and instance variables
public class Employee{
    // Instance variables
    private final String name;
    private double salary;

    // Constructor to initialize name
    public Employee(String empName) {
        name = empName; // Fixed typo from empSal
    }

    // Setter method for salary
    public void setSalary(double empSalary) {
        salary = empSalary;
    }

    // Method to print employee details
    public void printEmp() {
        System.out.println("Name: " + name);
        System.out.println("Salary: $" + salary);
    }

    // Main method to test the Employee class
    public static void main(String[] args) {
        Employee empOne = new Employee("Ransaka"); // create an employee
        empOne.setSalary(1000);                    // set the salary
        empOne.printEmp();                         // print the details
    }
}
