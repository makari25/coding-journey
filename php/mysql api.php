<?php
$con = mysqli_connect("localhost", "root", "", "testdb");

if (mysqli_connect_errno()) {
    echo "Failed to connect to MySQL: " . mysqli_connect_error();
    exit();
} else {
    echo "Connection established successfully <br>";
}

$sql = "SELECT * FROM employee";
$result = mysqli_query($con, $sql);

if ($result) {
    while ($row = mysqli_fetch_row($result)) {
        echo "emp_id -> " . $row[0] . "<br>";
        echo "emp_name -> " . $row[1] . "<br>";
        echo "emp_address -> " . $row[2] . "<br>";
        echo "emp_salary -> " . $row[3] . "<br>";
        echo "<hr>";
    }

    mysqli_free_result($result);
} else {
    echo "Error executing query: " . mysqli_error($con);
}

mysqli_close($con);
?>
