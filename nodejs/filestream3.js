// Extracting File Name and Extension
const filename = "nodejs/desktop/script.js";
const extension = path.extname(filename);
const file = path.basename(filename);

console.log(file);      // script.js
console.log(extension); // .js
