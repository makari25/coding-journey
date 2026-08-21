#include <stdio.h>

int factorial(int n)
{
    if (n <= 1)
    {
        return 1;
    }
    return n * factorial(n - 1);
}

int fibonacci(int n)
{
    if (n <= 0)
    {
        return 0;
    }
    if (n == 1)
    {
        return 1;
    }
    return fibonacci(n - 1) + fibonacci(n - 2);
}

int power(int base, int exp)
{
    if (exp == 0)
    {
        return 1;
    }
    return base * power(base, exp - 1);
}

int sumDigits(int n)
{
    if (n == 0)
    {
        return 0;
    }
    return (n % 10) + sumDigits(n / 10);
}

void printReverse(char str[], int index)
{
    if (str[index] == '\0')
    {
        return;
    }
    printReverse(str, index + 1);
    printf("%c", str[index]);
}

int gcd(int a, int b)
{
    if (b == 0)
    {
        return a;
    }
    return gcd(b, a % b);
}

int main()
{
    printf("Factorial of 6: %d\n", factorial(6));

    printf("\nFibonacci sequence (first 10):\n");
    for (int i = 0; i < 10; i++)
    {
        printf("%d ", fibonacci(i));
    }
    printf("\n");

    printf("\n2^10 = %d\n", power(2, 10));

    printf("\nSum of digits of 12345: %d\n", sumDigits(12345));

    printf("\nString 'Hello' in reverse: ");
    printReverse("Hello", 0);
    printf("\n");

    printf("\nGCD of 48 and 18: %d\n", gcd(48, 18));

    return 0;
}