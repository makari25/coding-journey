console.log("Welecome to node.js tutorials online stay tuned!");

var http = require('http');
var server = http.createServer(function(req, res){
    res.writeHead(200, {"content-Type":"text/plain"});
    res.end("welcome to my first js server...to start node js server first run your folder in the cmd like cd desktop then cd nodejs the run node script.js and open in a browser the local host 1234");
});

server.listen(1234, function(){
    console.log("Server started...")
})