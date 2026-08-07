import java.io.*;

public class InputOutputStreams {
    public static void main(String args[]) {
        try {
            byte bWrite[] = {11, 21, 3, 40, 5};

            // Correct class: FileOutputStream
            FileOutputStream os = new FileOutputStream("d:\\test.txt");
            for (int x = 0; x < bWrite.length; x++) {
                os.write(bWrite[x]);
            }
            os.close();

            // Correct class: FileInputStream
            FileInputStream is = new FileInputStream("d:\\test.txt");
            int size = is.available();

            for (int i = 0; i < size; i++) {
                System.out.print((int) is.read() + " ");
            }
            is.close();
        } catch (IOException e) {
            System.out.print("Exception: " + e.getMessage());
        }
    }
}
