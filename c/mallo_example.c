#include <stdio.h>
#include <stdlib.h>

int main()
{
    int *ptr = (int *)malloc(5 * sizeof(int));

    if (ptr == NULL)
    {
        printf("Memory allocation failed!\n");
        return 1;
    }

    printf("Memory allocated successfully\n");
    printf("Enter 5 integers:\n");
    for (int i = 0; i < 5; i++)
    {
        scanf("%d", &ptr[i]);
    }

    printf("\nYou entered:\n");
    for (int i = 0; i < 5; i++)
    {
        printf("%d ", ptr[i]);
    }
    printf("\n");

    int sum = 0;
    for (int i = 0; i < 5; i++)
    {
        sum += ptr[i];
    }
    printf("Sum: %d\n", sum);

    free(ptr);
    ptr = NULL;

    printf("\nAfter free, ptr = %p\n", (void *)ptr);

    return 0;
}