class Outer_Demo{
    int num;

    public Outer_Demo() {
    }

    public int getNum() {
        return num;
    }

    public void setNum(int num) {
        this.num = num;
    }
    private class Inner_Demo{
        public void print(){
            System.out.println("\n");
            System.out.println("This is inner class");
        }
    }
    void display_inner(){
        Inner_Demo inner = new Inner_Demo();
        inner.print();
    }
}
public class InnerClass{
    public static void main(String args[]){
        Outer_Demo outer = new Outer_Demo();
        outer.display_inner();
    }
}