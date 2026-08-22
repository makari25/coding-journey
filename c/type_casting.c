#include <stdio.h>

int main()
{
    int a = 10, b = 3;

    printf("Without casting: %d / %d = %d\n", a, b, a / b);
    printf("With casting: %d / %d = %.2f\n", a, b, (float)a / b);

    int intVal = 65;
    char charVal = (char)intVal;
    printf("\nInt %d to char: %c\n", intVal, charVal);

    char letter = 'A';
    int asciiVal = (int)letter;
    printf("Char '%c' to int: %d\n", letter, asciiVal);

    float f = 3.99;
    int truncated = (int)f;
    printf("\nFloat %.2f to int: %d\n", f, truncated);

    double d = 3.14159265359;
    float fVal = (float)d;
    printf("Double %.11lf to float: %.6f\n", d, fVal);

    long long bigNum = 123456789012345;
    int smallNum = (int)bigNum;
    printf("\nLong long %lld to int: %d\n", bigNum, smallNum);

    int *ptr = (int *)0x1000;
    printf("\nInteger 0x1000 to pointer: %p\n", (void *)ptr);

    unsigned int uVal = 4294967295u;
    int sVal = (int)uVal;
    printf("\nUnsigned %u to signed: %d\n", uVal, sVal);

    printf("\nImplicit casting examples:\n");
    int i = 10;
    float f2 = i;
    printf("int %d to float: %.2f\n", i, f2);

    char c = 'Z';
    int i2 = c;
    printf("char '%c' to int: %d\n", c, i2);

    float f3 = 3.14f;
    double d2 = f3;
    printf("float %.2f to double: %.6lf\n", f3, d2);

    return 0;
}