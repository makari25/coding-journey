#include <stdio.h>

int add(int a, int b)
{
    return a + b;
}

float divide(int a, int b)
{
    return (float)a / b;
}

void swap(int a, int b)
{
    int temp = a;
    a = b;
    b = temp;
    printf("Inside swap: a = %d, b = %d\n", a, b);
}

int factorial(int n)
{
    if (n <= 1)
    {
        return 1;
    }
    return n * factorial(n - 1);
}

int isEven(int n)
{
    return n % 2 == 0;
}

int isPrime(int n)
{
    if (n <= 1)
    {
        return 0;
    }
    for (int i = 2; i * i <= n; i++)
    {
        if (n % i == 0)
        {
            return 0;
        }
    }
    return 1;
}

int main()
{
    printf("Addition: %d + %d = %d\n", 10, 20, add(10, 20));
    printf("Division: %d / %d = %.2f\n", 10, 3, divide(10, 3));

    int x = 5, y = 10;
    printf("\nBefore swap: x = %d, y = %d\n", x, y);
    swap(x, y);
    printf("After swap: x = %d, y = %d\n", x, y);

    printf("\nFactorial of 5 = %d\n", factorial(5));

    int num = 17;
    printf("\n%d is %s\n", num, isEven(num) ? "Even" : "Odd");
    printf("%d is %s\n", num, isPrime(num) ? "Prime" : "Not Prime");

    return 0;
}