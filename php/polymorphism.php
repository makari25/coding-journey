<?php
abstract class Shape 
{
    abstract protected function area();
}

class Rectangle extends Shape
{
    public $l, $b;

    public function __construct($x, $y)
    {
        $this->l = $x;
        $this->b = $y;
    }

    public function area()
    {
        return $this->l * $this->b;
    }
}

class Circle extends Shape
{
    public $r;

    public function __construct($x)
    {
        $this->r = $x;
    }

    public function area()
    {
        $pi = 3.142;
        return pow($this->r, 2) * $pi;
    }
}

// Test the classes
$rl = new Rectangle(10, 20);
$area = $rl->area();
echo "Area of rectangle = $area<br>";

$cl = new Circle(10);
$area = $cl->area();
echo "Area of circle = $area<br>";
?>
