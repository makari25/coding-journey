import java.io.File;
public class FileNavigation{
    public static void main(String args[]){
        String dirname = "d:\\tmp\\user\\java\\bin";
        File d = new File (dirname);
        System.out.println("directory created");
        d.mkdirs();
    }
}