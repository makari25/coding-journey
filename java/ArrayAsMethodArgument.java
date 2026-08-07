public class ArrayAsMethodArgument{
    public static void printArray(int[] array){
        for (int i = 0; i < array.length; i++) {
            System.out.print(array[i] + " ");
        }
    }
    public static void main(String[] args){
        int []arr=new int[] {3,1,2,6,4,20};
        printArray(arr);
    }
}