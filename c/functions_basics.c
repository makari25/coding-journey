#include <stdio.h>

void sayHello()
{
    printf("Hello from function!\n");
}

void printLine()
{
    printf("--------------------\n");
}

void greetUser(char name[])
{
    printf("Welcome, %s!\n", name);
}

int getSquare(int num)
{
    return num * num;
}

int main()
{
    sayHello();
    printLine();

    greetUser("Alice");
    greetUser("Bob");
    printLine();

    int n = 5;
    printf("Square of %d = %d\n", n, getSquare(n));
    printf("Square of %d = %d\n", 7, getSquare(7));

    return 0;
}