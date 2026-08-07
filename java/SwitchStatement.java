public class SwitchStatement{
    public static void main(String args[]){
        char grade = 'C';
        switch(grade)
        {
            case 'A':
            System.out.println("Excellent!");
            case 'B':
            System.out.println("Electrifying!");
            case 'C':
            System.out.println("Finish your story");
            case 'D':
            System.out.println("Rise above all!");
            case 'E':
            case 'F':
            System.out.println("Better Know why you exist!");
            break;
            default :
            System.out.println("Invalid grade!");
        }
            System.out.println("Your grade is " + grade);
        
    }
}