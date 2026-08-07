import java.io.File;

public class DirectoryListing {
    public static void main(String[] args) {
        File file = new File("d:\\tmp");

        if (file.exists() && file.isDirectory()) {
            String[] paths = file.list();

            if (paths != null && paths.length > 0) {
                for (String path : paths) {
                    System.out.println(path);
                }
            } else {
                System.out.println("The directory is empty.");
            }
        } else {
            System.out.println("Directory does not exist or is not a directory.");
        }
    }
}
