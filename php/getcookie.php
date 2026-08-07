
<html>
<head>
    <title>Accessing cookies</title>
</head>

<body>
<?php
if (isset($_COOKIE["name"]))
    echo "<h1>Welcome " . $_COOKIE["name"] ."</h1><br />";
else
    echo "name not set" . "<br/>";
if( isset($_COOKIE["age"]))
    echo "<h1>age: " . $_COOKIE["age"] ."</h1><br />";
else
    echo "age not set". "<br/>";
?>
</body>
</html>