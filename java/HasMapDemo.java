import java.util.*;
public class HasMapDemo {
    public static void main(String [] args){
        Map<Integer, String> empInfo=new TreeMap<Integer, String>();
        empInfo.put(15,"Jack");
        empInfo.put(45,"Jill");
        empInfo.put(23,"Johny");
        empInfo.put(32,"wesley");
        empInfo.put(24,"Knight");
        
            System.out.println(empInfo);
        
    }
}