// Renaming a File
const oldPath = __dirname + "/data.txt";
const newPath = __dirname + "/dir/newname.txt";

fs.rename(oldPath, newPath, (error) => {
    if (error) {
        console.error("Rename error: " + error.message);
    } else {
        console.log("Successfully renamed the file!");
    }
});
