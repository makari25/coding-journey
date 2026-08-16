export const API_URL = "https://api.example.com";

export function formatName(first: string, last: string): string {
    return `${last}, ${first}`;
}

export interface Config {
    debug: boolean;
}

export default class Logger {
    log(msg: string) {
        console.log(`[LOG]: ${msg}`);
    }
}