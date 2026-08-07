<!DOCTYPE html>
<html>
<head>
    <title>Secure Employee Form</title>
</head>
<body>

<?php
if ($_SERVER["REQUEST_METHOD"] == "POST" && isset($_POST['add'])) {
    // Database connection
    $dbhost = 'localhost';
    $dbuser = 'root';
    $dbpass = '';
    $dbname = 'testdb';

    $conn = new mysqli($dbhost, $dbuser, $dbpass, $dbname);

    // Check connection
    if ($conn->connect_error) {
        die("Connection failed: " . $conn->connect_error);
    }

    // Collect and sanitize input
    $emp_name = trim($_POST['emp_name']);
    $emp_address = trim($_POST['emp_address']);
    $emp_salary = trim($_POST['emp_salary']);

    // Validate input
    if (empty($emp_name) || empty($emp_address) || !is_numeric($emp_salary)) {
        echo "<p style='color:red;'>Please fill all fields correctly.</p>";
    } else {
        // Prepare and bind
        $stmt = $conn->prepare("INSERT INTO employee (emp_name, emp_address, emp_salary) VALUES (?, ?, ?)");
        $stmt->bind_param("ssi", $emp_name, $emp_address, $emp_salary);

        if ($stmt->execute()) {
            echo "<p style='color:green;'>Employee added successfully!</p>";
        } else {
            echo "<p style='color:red;'>Error: " . $stmt->error . "</p>";
        }

        $stmt->close();
    }

    $conn->close();
}
?>

<!-- Employee Form -->
<form method="post" action="<?php echo htmlspecialchars($_SERVER['PHP_SELF']); ?>">
    <table border="0">
        <tr>
            <td>Employee Name:</td>
            <td><input type="text" name="emp_name" required></td>
        </tr>
        <tr>
            <td>Address:</td>
            <td><input type="text" name="emp_address" required></td>
        </tr>
        <tr>
            <td>Salary:</td>
            <td><input type="number" name="emp_salary" step="any" required></td>
        </tr>
        <tr>
            <td></td>
            <td><input type="submit" name="add" value="Add Employee"></td>
        </tr>
    </table>
</form>

</body>
</html>
