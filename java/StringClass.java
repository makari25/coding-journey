public class StringClass{
    public static void main(String args[]){
        //string creation
        char[] helloArray = { 'h', 'e', 'l', 'l', 'o', '.'};
        String helloString = new String(helloArray);
        System.out.println( helloString );
        //string length
        int len = helloString.length();
        System.out.println("string length is : " + len);
        //string concatenation
        String string1 = "saw i was";
        System.out.println("Dot" + string1 + " Tod");

    }
}