<?php
declare(strict_types = 1);
echo "scalar type declaration<br>";
function average (int $x, int $y): int {
    $value=($x+$y)/2.555;
    return $value;
}
$avg=average(10,20);
echo "average=$avg";
?>