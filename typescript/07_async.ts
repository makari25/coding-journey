interface ApiUser {
    id: number;
    name: string;
    email: string;
}

function fetchUser(id: number): Promise<ApiUser> {
    return new Promise((resolve, reject) => {
        setTimeout(() => {
            if (id === 1) {
                resolve({ id: 1, name: "John", email: "john@test.com" });
            } else {
                reject(new Error("User not found"));
            }
        }, 1000);
    });
}

async function getUser(id: number): Promise<void> {
    try {
        const user = await fetchUser(id);
        console.log(`Fetched: ${user.name}`);
    } catch (error) {
        if (error instanceof Error) {
            console.error(error.message);
        }
    }
}

async function fetchJsonData(): Promise<void> {
    try {
        const response = await fetch("https://jsonplaceholder.typicode.com/posts/1");
        if (!response.ok) {
            throw new Error(`HTTP error! status: ${response.status}`);
        }
        const data = await response.json();
        console.log(data);
    } catch (error) {
        console.error("Fetch failed:", error);
    }
}

getUser(1);