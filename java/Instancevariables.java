// A case study: Employee class
class Employee {
    // Instance variables
    String name;
    int age;
    String designation;  //
    double salary;

    
    public Employee(String name) {
        this.name = name;
    }

    
    public void setAge(int empAge) {
        age = empAge;
    }
    public void setDesignation(String empDesign) {
        designation = empDesign;
    }
    public void setSalary(double empSalary) {
        salary = empSalary;
    }
    public void printEmployee() {  // fixed method name and added parentheses
        System.out.println("Name: " + name);
        System.out.println("Age: " + age);
        System.out.println("Designation: " + designation);
        System.out.println("Salary: $" + salary);
    }
}

// Main class to test Employee class
public class  Instancevariables{
    public static void main(String[] args) {
        // Creating first employee object
        Employee empOne = new Employee("James Smith");
        empOne.setAge(45);
        empOne.setDesignation("Senior Teacher");
        empOne.setSalary(10000);
        empOne.printEmployee();  // fixed method name

        // Creating second employee object
        Employee empTwo = new Employee("Mary Smith");  // fixed typo in name
        empTwo.setAge(56);
        empTwo.setDesignation("Senior Engineer");
        empTwo.setSalary(10450);
        empTwo.printEmployee();  // fixed method name
    }
}
