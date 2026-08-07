public class ObjectAndClass {
    int age;
    String color;
          
   public void barking() {
        System.out.println("Barking");
    }
      
  public  void sleeping() {
        System.out.println("Sleeping");
    }
     
   public void setDog(int a, String c) {
        age = a;
        color = c;
    }

   
     public void printDog() {
        System.out.println("\nThis dog age is " + age + " and color is " + color);
    }

    public static void main(String[] args) {
        Dog d1 = new Dog();
        d1.setDog(10, "blue");
        d1.printDog();
    }
}
