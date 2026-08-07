import java.awt.*;
import java.awt.event.*;
import javax.swing.*;

public class GUISwingApp {
    public static void main(String args[]) {
        JFrame frame = new JFrame("Password Field Demo");

        JLabel label = new JLabel("User Name:");
        JTextField uname = new JTextField(20);

        JLabel plabel = new JLabel("Password:");
        JPasswordField pass = new JPasswordField(20);

        JButton subbtn = new JButton("Submit");
        JButton cancelbtn = new JButton("Cancel");

        // Attach action listeners
        subbtn.addActionListener(new PerformAction(uname, pass));
        cancelbtn.addActionListener(new PerformAction(uname, pass));

        JPanel panel = new JPanel();
        panel.setLayout(new FlowLayout());

        panel.add(label);
        panel.add(uname);
        panel.add(plabel);
        panel.add(pass);
        panel.add(subbtn);
        panel.add(cancelbtn);

        frame.getContentPane().add(panel);
        frame.setDefaultCloseOperation(JFrame.EXIT_ON_CLOSE);
        frame.setSize(350, 150);
        frame.setVisible(true);
    }
}

// Correct class name and implemented ActionListener interface
class PerformAction implements ActionListener {
    private JTextField uname;
    private JPasswordField pass;

    // Constructor to receive input fields
    public PerformAction(JTextField uname, JPasswordField pass) {
        this.uname = uname;
        this.pass = pass;
    }

    public void actionPerformed(ActionEvent e) {
        String caption = e.getActionCommand();
        if (caption.equals("Submit")) {
            String username = uname.getText();
            String password = new String(pass.getPassword()); // Convert char[] to String
            System.out.println("Username: " + username);
            System.out.println("Password: " + password);
            System.out.println("Logged In Successful");
        } else if (caption.equals("Cancel")) {
            System.out.println("Are you sure you want to exit?");
        }
    }
}
