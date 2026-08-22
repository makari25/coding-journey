#include <stdio.h>
#include <stdlib.h>

void demonstrateMemoryLeak()
{
    int *ptr = (int *)malloc(sizeof(int));
    *ptr = 100;
    printf("Inside function: %d\n", *ptr);
    free(ptr);
}

int* createArray(int size)
{
    int *arr = (int *)malloc(size * sizeof(int));
    if (arr != NULL)
    {
        for (int i = 0; i < size; i++)
        {
            arr[i] = i * 10;
        }
    }
    return arr;
}

int main()
{
    printf("Proper memory management:\n");

    int *ptr1 = (int *)malloc(sizeof(int));
    if (ptr1 != NULL)
    {
        *ptr1 = 42;
        printf("Value: %d\n", *ptr1);
        free(ptr1);
        ptr1 = NULL;
    }

    printf("\nFreeing array:\n");
    int *arr = (int *)malloc(5 * sizeof(int));
    if (arr != NULL)
    {
        for (int i = 0; i < 5; i++)
        {
            arr[i] = i;
        }
        for (int i = 0; i < 5; i++)
        {
            printf("%d ", arr[i]);
        }
        printf("\n");
        free(arr);
        arr = NULL;
    }

    printf("\nFunction returning allocated memory:\n");
    int *dynamicArr = createArray(5);
    if (dynamicArr != NULL)
    {
        for (int i = 0; i < 5; i++)
        {
            printf("%d ", dynamicArr[i]);
        }
        printf("\n");
        free(dynamicArr);
    }

    printf("\nDemonstrating proper cleanup in function:\n");
    demonstrateMemoryLeak();

    printf("\nDouble free prevention:\n");
    int *ptr2 = (int *)malloc(sizeof(int));
    if (ptr2 != NULL)
    {
        free(ptr2);
        ptr2 = NULL;
        if (ptr2 != NULL)
        {
            free(ptr2);
        }
        else
        {
            printf("Pointer is NULL, skipping free\n");
        }
    }

    return 0;
}