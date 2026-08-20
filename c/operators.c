#include <stdio.h>

int main()
{
    int a = 15, b = 4;

    printf("A: %d\n", a);
    printf("B: %d\n", b);

    printf("Arithmetic Operators:\n");
    printf("a + b = %d\n", a + b);
    printf("a - b = %d\n", a - b);
    printf("a * b = %d\n", a * b);
    printf("a / b = %d\n", a / b);
    printf("a %% b = %d\n", a % b);

    printf("\nRelational Operators:\n");
    printf("a == b: %d\n", a == b);
    printf("a != b: %d\n", a != b);
    printf("a > b: %d\n", a > b);
    printf("a < b: %d\n", a < b);
    printf("a >= b: %d\n", a >= b);
    printf("a <= b: %d\n", a <= b);

    printf("\nLogical Operators:\n");
    int x = 1, y = 0;
    printf("x && y: %d\n", x && y);
    printf("x || y: %d\n", x || y);
    printf("!x: %d\n", !x);

    printf("\nAssignment Operators:\n");
    int c = 10;
    c += 5;
    printf("c += 5: %d\n", c);
    c -= 3;
    printf("c -= 3: %d\n", c);
    c *= 2;
    printf("c *= 2: %d\n", c);
    c /= 4;
    printf("c /= 4: %d\n", c);
    c %= 3;
    printf("c %%= 3: %d\n", c);

    printf("\nIncrement/Decrement:\n");
    int d = 10;
    printf("d++: %d\n", d++);
    printf("After d++: %d\n", d);
    printf("++d: %d\n", ++d);
    printf("d--: %d\n", d--);
    printf("After d--: %d\n", d);
    printf("--d: %d\n", --d);

    printf("\nTernary Operator:\n");
    int num = 25;
    printf("%d is %s\n", num, (num % 2 == 0) ? "Even" : "Odd");

    printf("\nSizeof Operator:\n");
    printf("Size of int: %zu\n", sizeof(int));
    printf("Size of long: %zu\n", sizeof(long));

    return 0;
}