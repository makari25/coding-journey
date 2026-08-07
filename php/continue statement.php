
<html>
<head>
    <title>statement continue</title>
</head>

<body>
<?php
   $y=0;
   while($y<10)
  {
    $y++;
    $x=rand(1,10);
    echo $x. "<br/>";
    if ($x==5) continue;
    echo " random number $y : value : $x <br/>";
  }
?>
</body>
</html>