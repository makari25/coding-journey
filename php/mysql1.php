<?php
$dbhost = 'localhost';
$dbuser = 'root';
$dbpass = '';

// Connect to MySQL server
$con = mysqli_connect($dbhost, $dbuser, $dbpass);
if (!$con) {
    die('Could not connect: ' . mysqli_connect_error());
}
echo 'Connected successfully<br>';

// Create database
$sql = 'CREATE DATABASE IF NOT EXISTS testdb';
$retval = mysqli_query($con, $sql);
if (!$retval) {
    die('Could not create database: ' . mysqli_error($con));
}
echo "Database testdb created successfully<br>";

// Select the database
mysqli_select_db($con, 'testdb');

// Create table
$sql = 'CREATE TABLE IF NOT EXISTS employee (
    emp_id INT NOT NULL AUTO_INCREMENT,
    emp_name VARCHAR(20) NOT NULL,
    emp_address VARCHAR(20) NOT NULL,
    emp_salary INT NOT NULL,
    PRIMARY KEY (emp_id)
)';
$retval = mysqli_query($con, $sql);
if (!$retval) {
    die('Could not create table: ' . mysqli_error($con));
}
echo "Table employee created successfully<br>";

// Insert data
$sql = "INSERT INTO employee(emp_name, emp_address, emp_salary) VALUES('Rajiv', 'Nanded', 10000)";
$retval = mysqli_query($con, $sql);
if (!$retval) {
    die('Could not enter data: ' . mysqli_error($con));
}
echo "Entered data successfully<br>";

// Close connection
mysqli_close($con);
?>
