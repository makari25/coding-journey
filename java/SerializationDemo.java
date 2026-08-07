import java.io.*;
class Employee implements Serializable
{
    String name;
    int SSN;
    int number;
}
public class SerializationDemo
{
    public static void main(String [] args )
    {
        Employee e = new Employee();
        e.name = "Reyan All";
        e.SSN = 112233664
        ;
        e.number = 577;
        try{
            FileOutputStream fileOut = new FileOutputStream("\nc:\\employee.ser");
            ObjectOutputStream out = new ObjectOutputStream(fileOut);
            out.writeObject(e);
            out.close();
            fileOut.close();
            System.out.printf("\n Object is saved in c:\\employee.ser");
        }catch (IOException i){
            i.printStackTrace();
        }

        /*Employee e2 = null;
         try{
            FileInputStream fileOut = new FileIntputStream("\nc:\\employee.ser");
            ObjectIntputStream out = new ObjectIntputStream(fileIn);
            e2 = (Employee) in.readObject();
            in.close();
            filein.close();
        }catch (IOException i){
            i.printStackTrace();
            return;
    }catch(ClassNotFoundException c){
        System.out.println("Employee class not found");
        c.printStackTrace();
        return;
    }
    System.out.println("Deserialized Employee...");
    System.out.println("Name: " + e2.name);
    System.out.println("SSN: " + e2.SSN);
    System.out.println("Number: " + e2.number); */
  }
}