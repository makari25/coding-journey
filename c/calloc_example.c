#include <stdio.h>
#include <stdlib.h>

int main()
{
    int *ptr = (int *)calloc(5, sizeof(int));

    if (ptr == NULL)
    {
        printf("Memory allocation failed!\n");
        return 1;
    }

    printf("calloc initializes to zero:\n");
    for (int i = 0; i < 5; i++)
    {
        printf("ptr[%d] = %d\n", i, ptr[i]);
    }

    printf("\nEnter 5 integers:\n");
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

    float *fptr = (float *)calloc(3, sizeof(float));
    if (fptr != NULL)
    {
        printf("\ncalloc for float (initialized to 0.0):\n");
        for (int i = 0; i < 3; i++)
        {
            printf("%.2f ", fptr[i]);
        }
        printf("\n");
        free(fptr);
    }

    free(ptr);

    return 0;
}