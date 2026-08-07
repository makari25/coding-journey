import java.util.*;
public class ArrayListDemo {
    public static void main(String [] args){
        List<String> countries=new ArrayList<String>();
        countries.add("India");
        countries.add("Kenya");
        countries.add("Tanzania");
        countries.add("DRC");
        countries.add("Uganda");
        Iterator<String> i=countries.iterator();
        while(i.hasNext()){
            System.out.println(i.next());
        }
    }
}