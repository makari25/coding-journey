#include <stdio.h>

void printBinary(int num)
{
    printf("%d in binary: ", num);
    for (int i = 31; i >= 0; i--)
    {
        printf("%d", (num >> i) & 1);
        if (i % 8 == 0)
        {
            printf(" ");
        }
    }
    printf("\n");
}

int main()
{
    int a = 12, b = 10;

    printf("a = %d, b = %d\n\n", a, b);
    printBinary(a);
    printBinary(b);

    printf("\nBitwise AND (a & b):\n");
    printf("%d & %d = %d\n", a, b, a & b);
    printBinary(a & b);

    printf("\nBitwise OR (a | b):\n");
    printf("%d | %d = %d\n", a, b, a | b);
    printBinary(a | b);

    printf("\nBitwise XOR (a ^ b):\n");
    printf("%d ^ %d = %d\n", a, b, a ^ b);
    printBinary(a ^ b);

    printf("\nBitwise NOT (~a):\n");
    printf("~%d = %d\n", a, ~a);
    printBinary(~a);

    printf("\nLeft shift (a << 2):\n");
    printf("%d << 2 = %d\n", a, a << 2);
    printBinary(a << 2);

    printf("\nRight shift (a >> 2):\n");
    printf("%d >> 2 = %d\n", a, a >> 2);
    printBinary(a >> 2);

    printf("\nPractical uses:\n");
    printf("Check if number is odd: %d is %s\n", a, (a & 1) ? "Odd" : "Even");
    printf("Check if number is odd: %d is %s\n", b, (b & 1) ? "Odd" : "Even");

    int num = 15;
    printf("\nSet 3rd bit of %d: ", num);
    num = num | (1 << 3);
    printf("%d\n", num);
    printBinary(num);

    printf("\nClear 3rd bit: ");
    num = num & ~(1 << 3);
    printf("%d\n", num);
    printBinary(num);

    printf("\nToggle 2nd bit of %d: ", num);
    num = num ^ (1 << 2);
    printf("%d\n", num);
    printBinary(num);

    printf("\nSwap without temp variable:\n");
    int x = 5, y = 7;
    printf("Before: x=%d, y=%d\n", x, y);
    x = x ^ y;
    y = x ^ y;
    x = x ^ y;
    printf("After: x=%d, y=%d\n", x, y);

    return 0;
}