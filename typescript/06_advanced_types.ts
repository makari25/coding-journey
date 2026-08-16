type Flags = {
    option1: boolean;
    option2: boolean;
    option3: boolean;
};

type OptionalFlags<T> = {
    [K in keyof T]?: T[K];
};

type ReadonlyFlags = Readonly<Flags>;

type ExtractStringValues<T> = T extends string ? T : never;

type Colors = "red" | "green" | "blue" | 100;
type StringColors = ExtractStringValues<Colors>;

interface Admin {
    name: string;
    privileges: string[];
}

interface Employee {
    name: string;
    startDate: Date;
}

type UnknownEmployee = Employee | Admin;

function printEmployeeInformation(emp: UnknownEmployee) {
    console.log(`Name: ${emp.name}`);
    if ("privileges" in emp) {
        console.log(`Privileges: ${emp.privileges}`);
    }
    if (emp instanceof Date) {
        console.log(emp.getTime());
    }
}

type UnwrapPromise<T> = T extends Promise<infer U> ? U : T;
type Unwrapped = UnwrapPromise<Promise<string>>;