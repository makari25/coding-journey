class MyClass{
    int x;
    public MyClass(int i)
    {
        x=i;
    }
}
public class ParameterizedConstructor{
    public static void main(String [] args)
    {
        
        MyClass t1=new MyClass(10);
        MyClass t2=new MyClass(20);
        System.out.println("\n");
        System.out.println("\n");
        System.out.println(t1.x+" "+t2.x);
    }
}