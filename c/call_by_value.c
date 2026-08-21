#include <stdio.h>

void modifyValue(int x)
{
    x = 100;
    printf("Inside modifyValue: x = %d\n", x);
}

void trySwap(int a, int b)
{
    int temp = a;
    a = b;
    b = temp;
    printf("Inside trySwap: a = %d, b = %d\n", a, b);
}

int main()
{
    int num = 50;
    printf("Before modifyValue: num = %d\n", num);
    modifyValue(num);
    printf("After modifyValue: num = %d\n", num);

    printf("\n");
    int x = 10, y = 20;
    printf("Before trySwap: x = %d, y = %d\n", x, y);
    trySwap(x, y);
    printf("After trySwap: x = %d, y = %d\n", x, y);

    printf("\nCall by value means:\n");
    printf("- A copy of the argument is passed\n");
    printf("- Changes inside function don't affect original\n");
    printf("- Each parameter has its own memory location\n");

    return 0;
}