var fs = require("fs");
var domain = require("domain").create();

domain.run(function() {
    fs.readFile("data.txt", "utf8", function(error, data) {
        if (error) {
            throw error;  // This will be caught by the domain's error handler
        }
        console.log(data);
    });
});

domain.on("error", function(error) {
    console.log("The exception was caught!");
    console.log("Error details:", error.message);
});