#include <stdio.h>
#include <stdlib.h>

void updatePointer(int **pptr, int *newPtr)
{
    *pptr = newPtr;
}

void allocateInt(int **ptr, int value)
{
    *ptr = (int *)malloc(sizeof(int));
    if (*ptr != NULL)
    {
        **ptr = value;
    }
}

int main()
{
    int a = 10, b = 20, c = 30;

    int *ptr = &a;
    int **pptr = &ptr;

    printf("Value of a: %d\n", a);
    printf("Value using ptr: %d\n", *ptr);
    printf("Value using pptr: %d\n", **pptr);

    printf("\nChanging what ptr points to:\n");
    printf("Before: *ptr = %d\n", *ptr);
    *pptr = &b;
    printf("After: *ptr = %d\n", *ptr);

    printf("\nArray of pointers:\n");
    int *arr[3] = {&a, &b, &c};
    int **arrPtr = arr;

    for (int i = 0; i < 3; i++)
    {
        printf("*arrPtr[%d] = %d\n", i, *arrPtr[i]);
    }

    printf("\nTraversing array of pointers:\n");
    int **p = arr;
    for (int i = 0; i < 3; i++)
    {
        printf("**p = %d\n", **p);
        p++;
    }

    int *dynamicPtr;
    allocateInt(&dynamicPtr, 100);
    if (dynamicPtr != NULL)
    {
        printf("\nDynamically allocated value: %d\n", *dynamicPtr);
        free(dynamicPtr);
    }

    return 0;
}