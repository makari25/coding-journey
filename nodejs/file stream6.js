// Writing to a File
const writePath = __dirname + "/data.txt";
const dataToWrite = "Data is written in the file through Node.js programs...";

fs.writeFile(writePath, dataToWrite, (error) => {
    if (error) {
        console.error("Write error: " + error.message);
    } else {
        console.log("Successfully wrote to " + writePath);
    }
});
