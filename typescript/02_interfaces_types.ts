interface User {
    id: number;
    name: string;
    email?: string;
    readonly createdAt: Date;
}

type Status = "active" | "inactive" | "pending";
type ID = string | number;

interface Employee extends User {
    department: string;
    role: "admin" | "user";
}

type Admin = User & {
    permissions: string[];
};

const emp: Employee = {
    id: 1,
    name: "Bob",
    createdAt: new Date(),
    department: "IT",
    role: "admin",
};

type Point = {
    x: number;
    y: number;
};

interface Config {
    host: string;
    port: number;
    db: {
        name: string;
        creds: {
            user: string;
            pass: string;
        };
    };
}