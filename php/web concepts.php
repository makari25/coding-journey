
<html>
<head>
    <title>web concepts</title>
</head>

<body>
<p>Client side and server side script</p>
<script type="text/javascript">
    document.write("Client's date :"+Date()+"<br/>");
</script>
<?php
 date_default_timezone_set("Asia/calcutta");
 echo "server's date is " . date ("Y-m-d");
 echo "The time is " . date("h:i:sa");
?>
</body>
</html>