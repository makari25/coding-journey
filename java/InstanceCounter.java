// Modifier Types Example: Using private, protected, and static
public class InstanceCounter {
    // Static variable to hold the number of instances
    private static int numInstances;

    // Protected static method to return instance count
    protected static int getCount() {
        return numInstances;
    }

    // Private static method to increment instance count
    private static void addInstance() {
        numInstances++;
    }

    // Constructor - adds to the instance count whenever called
    public InstanceCounter() {
        InstanceCounter.addInstance();
    }

    // Main method to test instance counting
    public static void main(String[] arguments) {
        System.out.println("Starting with " +
            InstanceCounter.getCount() + " instances");

        // Create 500 instances of InstanceCounter
        for (int i = 0; i < 500; ++i) {
            new InstanceCounter();
        }

        System.out.println("Created " +
            InstanceCounter.getCount() + " instances");
    }
}
