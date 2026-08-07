<?php
echo "<p>coalesc operator in PHP 7</p>";
$user = $_GET['user'] ?? 'not passed';
echo "user name $user<br>";
echo "<p>ternitary operator result</p>";
$user = isset($_GET['user']) ? $_GET['user'] : 'not passed';
print("user name " . $user);
print("<br/>")
?>