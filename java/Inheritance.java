class Calculation{
    int z;
    public void addition(int x, int y){
        z = x+y;
        System.out.println("\n");
        System.out.println("The sum  of the given numbers is:" + z);
    }
    public void Substraction(int x, int y){
        z = x-y;
        System.out.println("The difference of the given numbers is:" + z);
    }
}
public class Inheritance extends Calculation{
    public void multiplication(int x, int y){
        z = x*y;
        System.out.println("The product of the given numbers is:" + z);

    }
    public static void main(String args[]){
        int a = 20, b = 10;
        demo.addition(a, b);
        demo.Substraction(a, b);
        demo.multiplication(a, b);
    }
}