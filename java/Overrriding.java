class Animal {
    public void move() {
        System.out.println("\n");
        System.out.println("Animals can move");
    }

}
class Mammal extends Animal{
@Override
public void move() {
        System.out.println("\n");
        System.out.println("Mammals can move");
    }
}
class Dog extends Mammal{
    @Override
public void move() {
        System.out.println("\n");
        System.out.println("Dogs can move");
    }
}
public class Overrriding extends Dog{
    public static void main(String args[]){
        Animal a = new Animal ();
        Mammal m = new Mammal ();
        Dog d = new Dog();

        a.move();
        d.move();
        m.move();



        System.out.println(m instanceof Animal);
        System.out.println(a instanceof Mammal);
        System.out.println(d instanceof Dog);
    }
}