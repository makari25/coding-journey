#include <stdio.h>

int main() {
    printf("=== 1. FOR LOOP & CONTINUE ===\n");
    // Standard for loop with continue (skipping number 5)
    for (int i = 1; i <= 5; i++) {
        if (i == 3) {
            printf("(skipping 3) ");
            continue; // Skips the rest of the loop body for i=3
        }
        printf("%d ", i);
    }
    printf("\n\n");

    printf("=== 2. WHILE LOOP & BREAK ===\n");
    // While loop running indefinitely until 'break' is hit
    int count = 0;
    while (1) { // Infinite loop
        printf("Count is %d\n", count);
        count++;
        if (count == 3) {
            printf("Breaking out of while loop.\n");
            break; // Exits the loop immediately
        }
    }
    printf("\n");

    printf("=== 3. DO-WHILE LOOP ===\n");
    // Do-while runs at least once
    int num = 10;
    do {
        printf("This prints once even though condition is false.\n");
    } while (num > 20);
    printf("\n");

    printf("=== 4. NESTED LOOPS (Multiplication Table) ===\n");
    // Nested loops: Outer loop rows, inner loop columns
    for (int i = 1; i <= 3; i++) {
        for (int j = 1; j <= 3; j++) {
            printf("%d x %d = %d\t", i, j, i * j);
        }
        printf("\n"); // Newline after every row
    }

    return 0;
}