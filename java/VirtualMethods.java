class Employee{
    private String name;
    private String address;
    private int number;

    public Employee(String name, String address, int number) {
        System.out.println("Constructing an Employee");
        this.name = name;
        this.address = address;
        this.number = number;
    }

    public Employee() {
        // Unused default constructor
    }

    public void mailCheck() {
        System.out.println("Mailing a check to " + this.name + " " + this.address + " " + this.number);
    }

    @Override
    public String toString() {
        return name + " " + address + " " + number;
    }

    public String getName() {
        return name;
    }

    public String getAddress() {
        return address;
    }

    public void setAddress(String newAddress) {
        address = newAddress;
    }

    public int getNumber() {
        return number;
    }
}

public class VirtualMethods {
    public static void main(String[] args) {
        Employee e = new Employee("Jack", "Mumbai", 12343534);
        System.out.println("Employee Name: " + e.getName());
        e.mailCheck(); // Demonstrating the mailCheck method
        System.out.println("Employee Info: " + e); // toString() implicitly called
    }
}
