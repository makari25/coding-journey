<?php
interface  button
{
    public function clicked();
}
class MyButton implements button
{
    public function clicked()
    {
        echo "MyButton clicked<br>";
    }
}
class YourButton implements button
{
    public function clicked()
    {
        echo"your button clicked<br>";
    }
}
$b1=new MyButton();
$b1->clicked();

$b2=new YourButton();
$b1->clicked();
?>