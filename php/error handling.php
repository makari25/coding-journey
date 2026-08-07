<?php
error_reporting(E_ERROR | E_WARNING); // Ensure warnings are shown
function handleError($errno, $errstr)
{
    echo "Error No: [$errno] $errstr <br>";
    echo "Terminating PHP Script";
    die();
}

set_error_handler("handleError");

// Attempt to open a non-existent file
$f = fopen("notpresent.txt", "r");

if ($f) {
    echo "File opened successfully<br>";
    fclose($f);
}
?>
