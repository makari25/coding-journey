public class Encapsulation{
    private String name;
    private String idNum;
    private int age;
    public String getName()
    {
        return name;
    }
    public String getIdNum()
    {
        return idNum;
    }
    public void setAge( int newAge){
         age = newAge;
    }
    public void setName(String newName){
        name = newName;
    }
    public void setIdNum(String newId){
        name = newId;
    }
    public static void main(String [] args)
    {
        Encapsulation et=new Encapsulation();
        et.setName("Ram");
        System.out.println(et.getName());
    }

    public int getAge() {
        return age;
    }
}