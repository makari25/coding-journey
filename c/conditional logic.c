#include <stdio.h>

int main() {
    int a = 10, b = 3;
    
    printf("=== OPERATORS ===\n");
    // Arithmetic Operators
    printf("Arithmetic: %d + %d = %d\n", a, b, a + b);
    printf("Modulus: %d %% %d = %d\n", a, b, a % b);
    
    // Logical and Relational Operators
    if (a > b && b != 0) {
        printf("Logical: a is greater than b AND b is not zero.\n");
    }

    printf("\n=== TERNARY OPERATOR ===\n");
    // Ternary: Short version of if-else
    (a % 2 == 0) ? printf("%d is Even\n", a) : printf("%d is Odd\n", a);

    printf("\=== NESTED IF & USER INPUT ===\n");
    int score;
    printf("Enter your score (0-100): ");
    scanf("%d", &score);

    // Nested if-else
    if (score >= 0 && score <= 100) {
        if (score >= 90) {
            printf("Grade: A\n");
        } else if (score >= 80) {
            printf("Grade: B\n");
        } else {
            printf("Grade: C or lower\n");
        }
    } else {
        printf("Invalid score.\n");
    }

    printf("\n=== SWITCH STATEMENT (Calculator) ===\n");
    char op;
    printf("Enter operator (+, -, *, /): ");
    scanf(" %c", &op); // Space before %c to consume newline
    
    switch(op) {
        case '+': printf("Result: %d\n", a + b); break;
        case '-': printf("Result: %d\n", a - b); break;
        case '*': printf("Result: %d\n", a * b); break;
        case '/': 
            if(b != 0) printf("Result: %.2f\n", (float)a / b); 
            else printf("Cannot divide by zero.\n");
            break;
        default: printf("Invalid Operator.\n");
    }

    return 0;
}