#include <stdio.h>

int globalVar = 100;

void function1()
{
    printf("Global variable in function1: %d\n", globalVar);
    globalVar = 200;
}

void function2()
{
    static int staticVar = 0;
    printf("Static variable: %d\n", staticVar);
    staticVar++;
}

void demonstrateLocal()
{
    int localVar = 10;
    printf("Local variable: %d\n", localVar);
    {
        int blockVar = 20;
        printf("Block variable: %d\n", blockVar);
        int localVar = 30;
        printf("Inner local variable: %d\n", localVar);
    }
    printf("Local variable after block: %d\n", localVar);
}

extern int externalVar;

int main()
{
    printf("Global variable initially: %d\n", globalVar);
    function1();
    printf("Global variable after function1: %d\n", globalVar);

    printf("\nCalling function2 multiple times:\n");
    function2();
    function2();
    function2();

    printf("\nDemonstrating local scope:\n");
    demonstrateLocal();

    register int regVar = 5;
    printf("\nRegister variable: %d\n", regVar);

    const int constVar = 50;
    printf("Constant variable: %d\n", constVar);

    volatile int volVar = 10;
    printf("Volatile variable: %d\n", volVar);

    return 0;
}

int externalVar = 500;