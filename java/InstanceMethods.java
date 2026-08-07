public class InstanceMethods{
    int puppyAge;
  //instance method
    public void Puppy(String name) {
        System.out.println("Name chosen is: " + name);
    }

    public void setAge(int age) {
        puppyAge = age;
    }

    public int getAge() {
        System.out.println("Puppy age is: " + puppyAge);
        return puppyAge;
    }

    public static void main(String[] args) {
        Puppy myPuppy = new Puppy("Tommy");
        myPuppy.setAge(2);
        myPuppy.getAge();
    }
}
