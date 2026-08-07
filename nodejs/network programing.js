var net = require("net");

var server = net.createServer(function(socket){
    socket.end("Hello and Goodbye!\n");
});
server.on("error", function(error){
    if (error.code === "EADDRINUSE") {
        console.error("Port is already in use");
    }
});
server.listen(1061, function() {
      console.log("server started...")
});