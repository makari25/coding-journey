import java.util.*;
public class HasSetDemo {
    public static void main(String [] args){
        Set<String> names=new HashSet<String>();
        names.add("Jack");
        names.add("Jill");
        names.add("Johny");
        names.add("wesley");
        names.add("Knight");
        Iterator<String> i=names.iterator();
        while(i.hasNext()){
            System.out.println(i.next());
        }
    }
}