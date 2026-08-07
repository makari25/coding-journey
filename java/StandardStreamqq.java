import java.io.*;

public class StandardStreamqq{
    @SuppressWarnings("ConvertToTryWithResources")
    public static void main(String args[]) throws IOException {
        BufferedReader reader = new BufferedReader(new InputStreamReader(System.in));
        System.out.println("\nEnter characters, 'q' to quit.");

        char c;
        do {
            c = (char) reader.read();
            System.out.print(c);
        } while (c != 'q');

        reader.close();
    }
}
