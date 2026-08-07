<?php
class Books {
    var $price;
    var $title;

    function __construct($par1, $par2) {
        $this->title = $par1;
        $this->price = $par2; // FIX: Was wrongly assigning to title again
    }

    function setPrice($par) {
        $this->price = $par;
    }

    function getPrice() {
        return $this->price;
    }

    function setTitle($par) {
        $this->title = $par;
    }

    function getTitle() {
        echo $this->title . " <br/>";
    }

    function getDetail() {
        echo "Title : $this->title, Price : $this->price<br/>";
    }
}

$physics = new Books("High School Physics", 10);
$maths = new Books("Algebra", 15);
$chemistry = new Books("Advanced chemistry", 7);

// FIX: These lines were incorrect — `getDetails()` is not a global function.
// It should be method calls on the objects.
$physics->getDetail();
$chemistry->getDetail();
$maths->getDetail();

echo "<p>physics price changed to 25</p>";
$physics->setPrice(25);

echo "<p>maths title changed</p>";
$maths->setTitle("Modern Algebra");

$physics->getDetail();
$maths->getDetail();
?>
