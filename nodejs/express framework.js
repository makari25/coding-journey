var express = require('express');
var app = express();
app.get('/', function (req, res){
    res.send('Hello World');
});
app.get('/aboutus', function (req, res){
    console.log("Got a GET request for list");
    res.send('About Us');
});
app.get('/list', function (req, res){
    console.log("Got a GET request for list");
    res.send('Page Listing');
});

var bodyParser = require('body-parser');

var urlencoderParser = bodyParser.urlencoded({ extended: false })

app.use(express.static('public'));

app.get('form', function (req, res){
    res.sendFile( _dirname + "/" + "form.html");
});
app.post('/process_post', urlencoderParser, function(req, res){
     response = {
        first_name:req.body.first_name,
        last_name:req.body.last_name
    };
    console.log(response);
    res.end(JSON.stringify(response));
})

var server = app.listen(8081, function (){
    var host = server.address() .address;
    var port = server.address() .port;
    console.log("Example app listening at http://$s:$s", host, port);
});