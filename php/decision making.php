
<html>
<head>
    <title>decision making</title>
</head>

<body>
<?php
$x=rand(1,100);
echo"Random number is $x <br/>";
if ($x<25)
    echo"number less than 25 <br/>";
elseif ($x<50)
    echo"number between 25-50 <br/>"; 
else 
    echo"number is greater or equal to 50";

 $x=rand(1,10);
 $y=rand(1,10);
 $z=rand(1,4);

 echo "numbers: $x, $y operation code: $z";
 echo"\n";
 switch($z) {
    case 1: $r=$x+$y; break;
    case 2: $r=$x-$y; break;
    case 3: $r=$x*$y; break;
    case 4: $r=$x/$y; break;
 }

  echo"result = $r";
?>
</body>
</html>