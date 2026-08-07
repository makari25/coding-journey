<html>
    <body>
        <table>
            <?php
            foreach ($_SERVER as $key_name => $key_value)
            {
                echo "<tr>";
                echo "<td>" . $key_name . "</td>";
                echo "<td>" . $key_value . "</td>";
                echo "</tr>";
            }
            ?>
        </table>
    </body>
</html>