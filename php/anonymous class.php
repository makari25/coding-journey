<?php
$obj = new class(10)
{
    private $x;
    function __construct($x)       
    {
        $this->x = $x;
    }
    function add($x){
        return $this->x + $x;
    }
    function sub($x){
        return $this->x - $x;
    }
};
$result = $obj->add(20);
echo "addition=$result<br>";
$result = $obj->sub(6);
echo "substraction=$result<br>";

?>