public class WhileLoop{
    public static void main(String args[]){
        int x = 0;
        while ( x < 100 ){
            System.out.print("value of x : " + x);
            x++;
            System.out.print("\n");
        }
        for (; x < 20; x = x+1 ){
            System.out.print("value of x : " + x);
            x++;
            System.out.print("\n");
        }
    }
    
}