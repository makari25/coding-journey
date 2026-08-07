abstract class SuperClass{
    abstract void m (); //abstract method
}
class SubClass extends SuperClass{
    //implements  the abstract method
    @Override
    void m (){

    }
}
public class AbstractMethod{
    public static void main(String []args)
    {
        SuperClass sc=new SubClass();
        sc.m();
    }
}