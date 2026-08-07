import java.io.*;

public class CharacterStream {
    public static void main(String args[]) throws IOException {
        FileReader in = null;
        FileWriter out = null;
        try {
            in = new FileReader("d:\\input.txt");
            out = new FileWriter("d:\\output.txt");

            int c;
            while ((c = in.read()) != -1) {
                out.write(c);  // Corrected to lowercase 'c'
            }

            System.out.println("File copied successfully.");
        } finally {
            if (in != null) {
                in.close();
            }
            if (out != null) {
                out.close();
            }
        }
    }
}
