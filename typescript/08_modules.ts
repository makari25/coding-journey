import Logger, { API_URL, formatName, Config } from "./08_utils";

const config: Config = { debug: true };
console.log(API_URL);

const formatted = formatName("John", "Doe");
console.log(formatted);

const logger = new Logger();
logger.log("Modules working");