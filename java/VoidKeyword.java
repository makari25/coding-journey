public class VoidKeyword{
    public static void main (String [] args){
        methodRankPoints(255.3);
    }
    public static void methodRankPoints(double points){
        if (points >= 202.5){
            System.out.println("\n");
            System.out.println("Rank:Al");
        }
        else if (points >= 122.4){
            System.out.println("Rank:A2");
        }
        else {
            System.out.println("Rank:A3");
        }
    }
}