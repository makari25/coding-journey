function add(a: number, b: number): number {
    return a + b;
}

const subtract = (a: number, b: number): number => a - b;

function greet(name: string, greeting?: string): string {
    return `${greeting || "Hello"}, ${name}`;
}

function buildUser(name: string, age: number = 18): { name: string; age: number } {
    return { name, age };
}

function sum(...numbers: number[]): number {
    return numbers.reduce((acc, curr) => acc + curr, 0);
}

function overload(a: string): string;
function overload(a: number): number;
function overload(a: string | number): string | number {
    if (typeof a === "string") return a.toUpperCase();
    return a * 2;
}

console.log(overload("hello"));
console.log(overload(10));