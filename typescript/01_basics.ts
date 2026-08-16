let isDone: boolean = false;
let age: number = 30;
let userName: string = "Alice";
let bigInt: bigint = 100n;
let sym: symbol = Symbol("id");

let list: number[] = [1, 2, 3];
let genericList: Array<string> = ["a", "b"];
let tuple: [string, number] = ["hello", 10];

enum Direction {
    Up = "UP",
    Down = "DOWN",
    Left = "LEFT",
    Right = "RIGHT",
}
let move: Direction = Direction.Up;

let notSure: any = 4;
notSure = "maybe a string";

let uncertain: unknown = 4;
if (typeof uncertain === "string") {
    console.log(uncertain.toUpperCase());
}

function voidFunction(): void {
    console.log("Returns nothing");
}

let unusable: void = undefined;
let u: undefined = undefined;
let n: null = null;
//tsc 01_basics.ts
//node 01_basics.js
