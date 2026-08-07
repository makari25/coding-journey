import java.util.*;
public class InterfaceIterator{
    public static void main(String [] args){
        List<Integer> l=new ArrayList <Integer>();
        l.add(10);
        l.add(20);
        l.add(30);
        l.add(40);
        l.add(50);
        l.add(60);
        Iterator<Integer> i=l.iterator();
        while (i.hasNext()){
            System.out.println(i.next());
        }
    }
}