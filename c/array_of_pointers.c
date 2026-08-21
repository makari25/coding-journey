#include <stdio.h>
#include <string.h>

int main()
{
    int a = 10, b = 20, c = 30, d = 40;
    int *arr[4] = {&a, &b, &c, &d};

    printf("Array of int pointers:\n");
    for (int i = 0; i < 4; i++)
    {
        printf("arr[%d] points to value: %d\n", i, *arr[i]);
    }

    printf("\nModifying values through pointer array:\n");
    *arr[0] = 100;
    *arr[2] = 300;
    for (int i = 0; i < 4; i++)
    {
        printf("*arr[%d] = %d\n", i, *arr[i]);
    }

    printf("\nArray of string pointers:\n");
    char *fruits[] = {"Apple", "Banana", "Cherry", "Date", "Elderberry"};
    int n = 5;
    for (int i = 0; i < n; i++)
    {
        printf("fruits[%d] = %s (at %p)\n", i, fruits[i], (void *)fruits[i]);
    }

    printf("\nSorting string pointers (bubble sort):\n");
    for (int i = 0; i < n - 1; i++)
    {
        for (int j = 0; j < n - i - 1; j++)
        {
            if (strcmp(fruits[j], fruits[j + 1]) > 0)
            {
                char *temp = fruits[j];
                fruits[j] = fruits[j + 1];
                fruits[j + 1] = temp;
            }
        }
    }
    printf("Sorted fruits:\n");
    for (int i = 0; i < n; i++)
    {
        printf("%s\n", fruits[i]);
    }

    printf("\n2D array simulation with array of pointers:\n");
    int row0[] = {1, 2, 3};
    int row1[] = {4, 5, 6};
    int row2[] = {7, 8, 9};
    int *matrix[3] = {row0, row1, row2};
    for (int i = 0; i < 3; i++)
    {
        for (int j = 0; j < 3; j++)
        {
            printf("%d ", matrix[i][j]);
        }
        printf("\n");
    }

    return 0;
}