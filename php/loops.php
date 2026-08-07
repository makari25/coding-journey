
<html>
<head>
    <title>loops</title>
</head>

<body>
<?php
$i = 0;
while($i < 10){
    $i++;
    echo "number:$i<br/>";

    echo"<br/><br/>";
    $x=0;
    while ($x!=5)
    {
        $x=rand(1,10);
        echo"number: $x<br/>";
    }

     echo"<br/><br/>";
      echo"<br/><br/>";
    
    $i = 0;
      do {
        $i++;
        echo "number:$i<br/>";
      } while ( $i < 10);
    echo"<br/><br/>";
        $x=0;
    
        do {
        $x=rand(1,10);
        echo"number: $x<br/>";
    } while ($x!=5);


    echo"<br/><br/>";
    echo"<br/><br/>";
    echo"<br/><br/>";
    for ($x=1; $x<=10; $x++)
    {
        echo$x." ";
    }
 echo"<br/><br/>";
    for ($x=0; $x!=5; $x++)
    {
        $x=rand(1,10);
        echo$x." ";
    }
 echo"<br/><br/>";
 $arr=array(10,20,30,40,50);
   for ($x=0; $x<=4; $x++)
    {
       print $arr[$x]." ";
    } 

    
    echo"<br/><br/>";
    echo"<br/><br/>";
    echo"<br/><br/>";

    $arr = array("c", "c++", "java", "php", "javascript");
    foreach ($arr as $key=>$val )
    {
        echo$val. " ";
    }
     echo"<br/><br/>";
     $arr = array("name" => "c++", "age" => 145, "marks" => 89);
    foreach ($arr as $key=>$val )
    {
        echo"$key => $val <br/> ";
    }
 
}
?>
</body>
</html>