abstract class AnonymousInner{
    public abstract void mymethod();
}
public class AnonymousClass{
    public static void main(String args[]){
        AnonymousInner inner =  new AnonymousInner(){
            @SuppressWarnings("override")
            public void mymethod(){
            System.out.println("\n");
            System.out.println("This is an example of anonymous inner class"); 
            }
        };
        inner.mymethod();
    }
}