abstract class Employee {
    private String name;
    private String address;
    private int number;

    public Employee(String name, String address, int number){
        System.out.println("Constructing an Employee");
        this.name = name;
        this.address = address;
        this.number = number;
    }

    public abstract double computePay();  // fixed typo
    public abstract void mailCheck();

    public String getName(){
        return name;
    }

    public String getAddress(){
        return address;
    }

    public void setAddress(String newAddress){
        address = newAddress;
    }

    public int getNumber(){
        return number;
    }
}

class Manager extends Employee {
    private double salary;

    public Manager(String name, String address, int number, double salary) {
        super(name, address, number);
        this.salary = salary;
    }

    @Override
    public double computePay() {
        return salary;
    }

    @Override
    public void mailCheck() {
        System.out.println("Mailing check to Manager " + getName() + " at " + getAddress());
    }
}

public class AbstractClass {
    public static void main(String[] args) {
        Manager m = new Manager("Alice", "Nairobi", 12345, 75000.00);
        m.mailCheck();
        System.out.println("Pay: " + m.computePay());
    }
}
