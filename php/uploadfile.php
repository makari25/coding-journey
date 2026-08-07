<?php
      echo "<b>Upload: " . $_FILES["uploadfile"]["name"] . "</b><br/>";
      echo "<b>Type: " . $_FILES["uploadfile"]["type"] . "</b></br>";
      echo "<b>Size: " . ($_FILES["uploadfile"]["size"] /1024) . "Kb</b></br>";
      echo "<b>Stored in: " . $_FILES["uploadfile"]["tmp_name"] . "</b></br>";
if (file_exists($_FILES["uploadfile"]["name"]))
{
    echo $_FILES["uploadfile"]["name"] . "already exists. ";
}
else 
{
    move_uploaded_file($_FILES["uploadfile"]["name"],$_FILES["uploadfile"]["name"]);
    echo "<h3>file uploaded successfully</h3>";
}
?>