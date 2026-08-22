#include <stdio.h>
#include <string.h>

union Data
{
    int i;
    float f;
    char str[20];
};

union Number
{
    int intVal;
    float floatVal;
    double doubleVal;
};

int main()
{
    union Data data;

    data.i = 10;
    printf("data.i = %d\n", data.i);

    data.f = 220.5;
    printf("data.f = %.2f\n", data.f);
    printf("data.i (after float) = %d\n", data.i);

    strcpy(data.str, "Hello");
    printf("data.str = %s\n", data.str);
    printf("data.f (after string) = %.2f\n", data.f);

    printf("\nSize comparison:\n");
    printf("Size of union Data: %zu bytes\n", sizeof(union Data));
    printf("Size of int: %zu bytes\n", sizeof(int));
    printf("Size of float: %zu bytes\n", sizeof(float));
    printf("Size of char[20]: %zu bytes\n", sizeof(char[20]));

    printf("\nProper union usage:\n");
    union Number num;
    int type = 1;

    if (type == 1)
    {
        num.intVal = 42;
        printf("Integer value: %d\n", num.intVal);
    }
    else if (type == 2)
    {
        num.floatVal = 3.14f;
        printf("Float value: %.2f\n", num.floatVal);
    }
    else
    {
        num.doubleVal = 3.14159265359;
        printf("Double value: %.11lf\n", num.doubleVal);
    }

    union Data *ptr = &data;
    printf("\nUnion pointer:\n");
    strcpy(ptr->str, "Pointer");
    printf("ptr->str = %s\n", ptr->str);

    return 0;
}