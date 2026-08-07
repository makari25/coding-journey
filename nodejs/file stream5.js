// Reading File
const readPath = __dirname + "/data.txt";
fs.readFile(readPath, "utf8", (error, data) => {
    if (error) {
        console.log("Read error: " + error.message);
    } else {
        console.log(data);
    }
});
