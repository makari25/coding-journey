#include <stdio.h>
#include <stdarg.h>

int sum(int count, ...)
{
    va_list args;
    va_start(args, count);

    int total = 0;
    for (int i = 0; i < count; i++)
    {
        total += va_arg(args, int);
    }

    va_end(args);
    return total;
}

double average(int count, ...)
{
    va_list args;
    va_start(args, count);

    double total = 0;
    for (int i = 0; i < count; i++)
    {
        total += va_arg(args, double);
    }

    va_end(args);
    return total / count;
}

void printStrings(int count, ...)
{
    va_list args;
    va_start(args, count);

    for (int i = 0; i < count; i++)
    {
        char *str = va_arg(args, char *);
        printf("%s ", str);
    }
    printf("\n");

    va_end(args);
}

void printMixed(int count, ...)
{
    va_list args;
    va_start(args, count);

    for (int i = 0; i < count; i++)
    {
        int type = va_arg(args, int);
        switch (type)
        {
        case 1:
            printf("Int: %d ", va_arg(args, int));
            break;
        case 2:
            printf("Double: %.2f ", va_arg(args, double));
            break;
        case 3:
            printf("String: %s ", va_arg(args, char *));
            break;
        }
    }
    printf("\n");

    va_end(args);
}

int main()
{
    printf("Sum: %d\n", sum(5, 10, 20, 30, 40, 50));
    printf("Sum: %d\n", sum(3, 1, 2, 3));

    printf("\nAverage: %.2f\n", average(4, 85.5, 90.0, 78.5, 92.0));
    printf("Average: %.2f\n", average(3, 10.0, 20.0, 30.0));

    printf("\nPrint strings:\n");
    printStrings(4, "Hello", "World", "C", "Programming");

    printf("\nPrint mixed types:\n");
    printMixed(4, 1, 42, 2, 3.14, 3, "Hello");

    return 0;
}