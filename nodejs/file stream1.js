// Path and Directory Operations
console.log("File Name: " + __filename); // Correct variable: __filename (not _filename)
console.log("Location: " + __dirname);   // Correct variable: __dirname (not _dirname)
console.log("Current Working Directory: " + process.cwd()); // Lowercase 'p'

try {
    process.chdir("/"); // Changes directory to root
} catch (exception) {
    console.error("chdir error: " + exception.message);
}

console.log("Current Working Directory is now: " + process.cwd());
