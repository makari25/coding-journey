import java.util.*;
public class ElapsedTime{
    public static void main(String args[]) {
        try{
            System.out.println("\n");
            System.out.println("\n");
            long start = System.currentTimeMillis( );
            System.out.println(new Date( ) + "\n");
            long end = System.currentTimeMillis( );
            System.out.println(new Date( ) + "\n");
            long diff = end - start;
            System.out.println("Difference is : " + diff);
        }catch (Exception e) {
            System.out.println("Got an exception!");
        }
    }
}