var fs = require('fs');
var net = require('net');
var filename = process.argv[2];
var server = net.createServer(function(connection){
    console.log("connected...");
    connection.write(JSON.stringify({
        type: 'watching',
        file: filename
    }) +"\n");

    var watcher = fs.watch(filename, function() {
        connection.write(JSON.stringify({
            type:"changed",
            file:filename
        }) +"\n");
    });
    connection.on("close", function(){
        console.log("Disconnected...");
        watcher.close();
    });
});
if (!filename) {
    throw Error('No target filename was specified.');

}
server.listen(1061, function(){
    console.log('Listening for subscribers...');
});