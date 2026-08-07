<?php
$name='Tutorials point';
$string1='Welcome $name';
$string2='Welcome $name';
echo $string1 . '<br/>';
echo $string1 . '<br/>';
echo " Welcome to \"PHP tutorials\" <br/>";
print "price=\$25<br/>";
print "hello <br> how are you";
$var= <<<WELCOME
Hello<br>
welcome to "$name". <br/>
this is a video tutorial on PHP 
WELCOME;
echo $var;

echo "<br/>";
echo "<br/>";
$x="Hello World";
$l=strlen($x);
echo "length of string\"$x\" is $l<br\>";
$pos= strpos($x,"Wor");
echo "position of \"Wor\" in $x is $pos<br/>";
echo str_shuffle($x) ."<br/>";
echo strtoupper($x) ."<br/>";
print_r(str_split($x));
?>