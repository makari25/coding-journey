abstract class Animal {
    constructor(public name: string) {}
    abstract makeSound(): void;
    move(): void {
        console.log(`${this.name} moves`);
    }
}

class Dog extends Animal {
    constructor(name: string, public breed: string) {
        super(name);
    }
    makeSound(): void {
        console.log("Woof");
    }
}

class Person {
    private _age: number = 0;

    constructor(public firstName: string, public lastName: string) {}

    get age(): number {
        return this._age;
    }

    set age(value: number) {
        if (value < 0) throw new Error("Age cannot be negative");
        this._age = value;
    }

    get fullName(): string {
        return `${this.firstName} ${this.lastName}`;
    }
}

interface Printable {
    print(): void;
}

class Report implements Printable {
    constructor(public title: string) {}
    print(): void {
        console.log(`Printing: ${this.title}`);
    }
}

const dog = new Dog("Rex", "Shepherd");
dog.makeSound();

const p = new Person("John", "Doe");
p.age = 30;
console.log(p.fullName);