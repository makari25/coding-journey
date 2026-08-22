#include <stdio.h>
#include "math_ops.h"

int main()
{
    int x = 20, y = 5;

    printf("Math Operations:\n");
    printf("%d + %d = %d\n", x, y, add(x, y));
    printf("%d - %d = %d\n", x, y, subtract(x, y));
    printf("%d * %d = %d\n", x, y, multiply(x, y));
    printf("%d / %d = %.2f\n", x, y, divide(x, y));

    return 0;
}