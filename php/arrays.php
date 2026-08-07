
<html>
<head>
    <title>arrays</title>
</head>

<body>
<?php
$numbers = array(1, 2, 3, 4, 5);
echo "foreach loop <br/>";
foreach ( $numbers as $value )
 {
    echo "value is $value <br/>";
 }
 echo "for loop <br/>";
 for ($i=0;$i<count($numbers); $i++)
 {
    echo "value is $numbers[$i] <br/>";
 }
 echo "<br/><br/>";

 $numbers[0] = "one";
 $numbers[1] = "two";
 $numbers[2] = "three";
 $numbers[3] = "four";
 $numbers[4] = "five";
 foreach ( $numbers as $value )
 {
     echo "value is $value <br/>";
 }

echo "<br/><br/>";
echo "<br/><br/>";
echo "<br/><br/>";
$marks = array(
    "Rameshi" => array("physics" => 36,"bio" => 66,"chem" => 76),
    "Ravinia" => array("physics" => 86,"bio" => 60,"chem" => 96),
    "Rameshi" => array("physics" => 96,"bio" => 96,"chem" => 56)
);
foreach($marks as $nm=>$subs)
{
    echo"name : $nm ";
    foreach($subs as $sub=>$n)
    {
        echo "$sub : $n";
    }
    echo "<br/>";
}

echo "<br/><br/>";
echo "<br/><br/>";
echo "<br/><br/>";
$marks=array("physics" => 66,"bio" => 60,"chem" => 70);
foreach($marks as $sub=>$mark)
{
    echo"marks in $sub - $mark <br/>";
}
foreach(array_keys($marks) as $k)
{
    echo"marks in $k : $marks[$k] <br/>";
}

echo "<br/><br/>";
echo "<br/><br/>";
echo "<br/><br/>";
$arr1=array_fill(0,7,5);
foreach ($arr1 as $a)
{
    echo $a . "<br/>";
}
$arr=array(1=>"one",2=>"two",3=>"three");
foreach($arr1 as $a)
{
    echo"$k => $a <br/>";
}
print "keys: ";
print_r(array_keys($arr)); echo"<br/>";
print "values: ";
print_r(array_values($arr)); echo"<br/>";
print "flipped array : <br/>";
$newarr=array_flip($arr);
foreach($newarr as $k=>$v )
{
    echo "$k => $v <br/>";
}
$arr1=array(10,20,30,40,50);
print_r($arr1); echo "<br/>";
print"popped:";
array_pop($arr1);
print_r($arr1);echo "<br/>";
echo "pushed 25:";
array_push($arr1,25);
print_r($arr1);echo "<br/>";
$arr1=array_reverse($arr1);
print "reverse of array :";print_r($arr1); echo "<br/>";
sort($arr1);
print "sorted array :"; print_r($arr1); echo "<br/>";
print "array length :"; print count($arr1);
?>

</body>
</html>