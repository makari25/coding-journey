import java.io.File;

public class FileNavigation {
    public static void main(String args[]) {
        String dirname = "d:\\tmp\\user\\java\\bin";
        File d = new File(dirname);

        if (d.mkdirs()) {
            System.out.println("Directory created successfully.");
        } else {
            System.out.println("Failed to create directory or it already exists.");
        }
    }
}
