#include <stdio.h>

void printArray(int *arr, int size)
{
    for (int i = 0; i < size; i++)
    {
        printf("%d ", arr[i]);
    }
    printf("\n");
}

void doubleValues(int *arr, int size)
{
    for (int i = 0; i < size; i++)
    {
        arr[i] *= 2;
    }
}

int main()
{
    int arr[] = {5, 10, 15, 20, 25};
    int n = sizeof(arr) / sizeof(arr[0]);

    printf("Array name as pointer:\n");
    printf("arr: %p\n", (void *)arr);
    printf("&arr[0]: %p\n", (void *)&arr[0]);
    printf("&arr: %p\n", (void *)&arr);

    printf("\nDifferent notations, same result:\n");
    printf("arr[2] = %d\n", arr[2]);
    printf("*(arr + 2) = %d\n", *(arr + 2));
    printf("*(2 + arr) = %d\n", *(2 + arr));
    printf("2[arr] = %d\n", 2[arr]);

    printf("\nOriginal array: ");
    printArray(arr, n);

    doubleValues(arr, n);
    printf("After doubling: ");
    printArray(arr, n);

    printf("\nPointer to array:\n");
    int (*ptrToArray)[5] = &arr;
    printf("(*ptrToArray)[2] = %d\n", (*ptrToArray)[2]);

    printf("\nArray of pointers:\n");
    int a = 10, b = 20, c = 30;
    int *ptrArr[3] = {&a, &b, &c};
    for (int i = 0; i < 3; i++)
    {
        printf("*ptrArr[%d] = %d\n", i, *ptrArr[i]);
    }

    return 0;
}