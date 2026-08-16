interface User {
    id: number;
    name: string;
}

function identity<T>(arg: T): T {
    return arg;
}

interface Repository<T> {
    findById(id: number): T | undefined;
    create(item: T): T;
}

class UserService implements Repository<User> {
    private items: User[] = [];
    findById(id: number): User | undefined {
        return this.items.find((u) => u.id === id);
    }
    create(item: User): User {
        this.items.push(item);
        return item;
    }
}

function getLength<T extends { length: number }>(arg: T): number {
    return arg.length;
}

console.log(getLength("hello"));
console.log(getLength([1, 2, 3]));

interface Todo {
    title: string;
    description: string;
    done: boolean;
}

type PartialTodo = Partial<Todo>;
type TodoPreview = Pick<Todo, "title" | "done">;
type TodoCreate = Omit<Todo, "done">;
type StringMap = Record<string, string>;

const partial: PartialTodo = { title: "Test" };
const preview: TodoPreview = { title: "Test", done: false };
const create: TodoCreate = { title: "Test", description: "Desc" };
const map: StringMap = { key1: "val1" };