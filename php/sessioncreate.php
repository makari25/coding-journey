<?php
if (isset($_POST["submit"]))
{
    session_start();
    $_SESSION['user']=$_POST['name'];
    echo "session variable set <br/>";
    echo "<a href='checksession.php'><b>read session variables</b></a>";
    
     exit ();
}
?>
<html>
    <body>
        <form action="<?php $_PHP_SELF?>" method="POST">
            Name: <input type="text" name="name" />
            Age: <input type="text" name="age" />
            <input type="submit" name="submit" />
        </form>
    </body>
</html>