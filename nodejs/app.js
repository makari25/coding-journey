console.log("File Name"+ _filename);
console.log("Location"+ _dirname);
console.log("Current Working Directory"+ Process.cwd());
try {
   process.chdir("/");
}
catch (exception) {
    console.error("chdir error:"+ exception.message);
}
console.log("Current Working Directory is now: "+ Process.cwd());






var path = require("path");
var directories = ("nodejs", "desktop", "script.js")
var directory = directories.join(path.sep);

console.log(directory);

var path = require("path");
var filename = "nodejs/desktop/script.js";
var extension = path.extname(filename);
var file = path.basename(filename);
console.log(file);
console.log(extension); 





var fs = require("fs");
var path = "data.txt";
fs.exist(path, function(exists){
    if (exists) {
        console.log(path + " exists");

    }else {
        console.log("Doesn't exist");
    }
});




var fs = require("fs");
var path = _dirname + "/data.txt";
fs.readfile (path, "utf8", function(error,data){
    if(error) {
        console.log("read error: " + error.message)
    }else {console.log(data);

    }
});




var fs = require("fs");
var path = _dirname + "/data.txt";
var data = "Data is written in the file through node.js programs...";
fs.writeFile(path , data, function(error) {
    if(error) {
        console.error("Write error: " + error.message);

    }else{
        console.log("Succesfully Wrote " + path);
    }
});




var fs = require("fs");

var oldpath = _dirname + "/data.txt"
var newpath = _dirname + "/dir/newname.txt"

fs.rename(oldpath,newpath, function(error){
    if (error) {
        console.error("rename error: " + error.message);

    }else {
        console.log("successfully renamed the file!")
    }
})