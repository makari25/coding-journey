
<html>
<head>
    <title>user defined function</title>
</head>

<body>
<?php
   function welcome($nm)
   {
    echo "hello $nm<br/>";
    echo "Welcome to video Tutorial Library of tutorial points";

   }
   welcome("Drew");

 function area($l, $b)
   {
    $a=$l*$b;
    echo "<p>area=$a</p>";

   }
   area(10,20);
   
   function percentage($p, $c, $m, $ttl=300)
   {
    echo "p=$p, c=$c, m=$m, ttl=$ttl<br>";
    $percent=($p+$c+$m)*100/$ttl;
    echo "percentage=$percent<br>";

   }
  percentage(50, 60, 70);
  percentage(25, 30, 35,150);

  function average()
   {
    $args=func_get_args();
    print_r($args);echo "<br>";
    $sum=0;
    $count=func_num_args();
    for ($i=0;$i<func_num_args();$i++)
    {
        $sum+=$args[$i];
    }
    $avg=$sum/$count;
    return $avg;
    
   }
   $avg=average(10,20,30,40,50);
   echo"average=$avg";
?>
</body>
</html>