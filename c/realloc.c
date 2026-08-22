#include <stdio.h>
#include <stdlib.h>

int main()
{
    int *ptr = (int *)malloc(3 * sizeof(int));
    if (ptr == NULL)
    {
        printf("Memory allocation failed!\n");
        return 1;
    }

    printf("Initial allocation (3 elements):\n");
    ptr[0] = 10;
    ptr[1] = 20;
    ptr[2] = 30;
    for (int i = 0; i < 3; i++)
    {
        printf("%d ", ptr[i]);
    }
    printf("\n");

    printf("\nResizing to 5 elements...\n");
    int *newPtr = (int *)realloc(ptr, 5 * sizeof(int));
    if (newPtr == NULL)
    {
        printf("Reallocation failed!\n");
        free(ptr);
        return 1;
    }
    ptr = newPtr;

    ptr[3] = 40;
    ptr[4] = 50;

    printf("After reallocation (5 elements):\n");
    for (int i = 0; i < 5; i++)
    {
        printf("%d ", ptr[i]);
    }
    printf("\n");

    printf("\nResizing to 2 elements...\n");
    newPtr = (int *)realloc(ptr, 2 * sizeof(int));
    if (newPtr != NULL)
    {
        ptr = newPtr;
        printf("After shrinking (2 elements):\n");
        for (int i = 0; i < 2; i++)
        {
            printf("%d ", ptr[i]);
        }
        printf("\n");
    }

    free(ptr);

    printf("\nUsing realloc like malloc (NULL pointer):\n");
    int *ptr2 = (int *)realloc(NULL, 4 * sizeof(int));
    if (ptr2 != NULL)
    {
        for (int i = 0; i < 4; i++)
        {
            ptr2[i] = (i + 1) * 10;
        }
        for (int i = 0; i < 4; i++)
        {
            printf("%d ", ptr2[i]);
        }
        printf("\n");
        free(ptr2);
    }

    return 0;
}