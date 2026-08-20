#include <stdio.h>

// 1. GLOBAL VARIABLE (Accessible everywhere)
int globalCounter = 0;

// 2. FUNCTION PROTOTYPE (Declares function before use)
int addNumbers(int a, int b);
void modifyGlobal();

int main() {
    // LOCAL VARIABLE (Only accessible in main)
    int localNum = 10;
    
    printf("Local variable: %d\n", localNum);
    printf("Global variable initial: %d\n", globalCounter);

    // Calling function with return value
    int sum = addNumbers(5, 10);
    printf("Sum returned: %d\n", sum);

    // Function modifying global state
    modifyGlobal();
    printf("Global variable modified: %d\n", globalCounter);

    return 0;
}

// Function Definition
int addNumbers(int a, int b) {
    return a + b;
}

void modifyGlobal() {
    // Can access and change global variable
    globalCounter = 100;
    // Cannot access 'localNum' from main here
}