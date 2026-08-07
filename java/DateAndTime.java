import java.util.Date;
public class DateAndTime{
    public static void main(String args[]){
        Date date = new Date();
        String str = String.format("Current Date/Time : %td", date);
        System.out.println("\n");
        System.out.println("\n");
        System.out.println(str);
        System.out.println();
        System.out.println("\n");
        System.out.println("\n");
        System.out.println(date.toString());
        System.out.println(date);
        System.out.println("\n");
        System.out.println("\n");
        System.out.printf("%1$s %2$tB %2$td, %2$ty", "Due date:", date);
        System.out.println();
        System.out.printf("%s %tB %<te, %<tY", "Due date:", date);
        System.out.println();
    }
}