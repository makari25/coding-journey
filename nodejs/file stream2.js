// Path Joining
const path = require("path");
const directories = ["nodejs", "desktop", "script.js"]; // Should be an array
const directory = directories.join(path.sep);           // Join with OS-specific separator

console.log(directory);
