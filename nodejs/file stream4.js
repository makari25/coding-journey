// File Existence Check (fs.exists is deprecated — use fs.existsSync or fs.access)
const fs = require("fs");
const filePath = "data.txt";

fs.access(filePath, fs.constants.F_OK, (err) => {
    if (err) {
        console.log("Doesn't exist");
    } else {
        console.log(filePath + " exists");
    }
});
