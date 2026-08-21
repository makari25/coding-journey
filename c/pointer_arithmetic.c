#include <stdio.h>

int main()
{
    int arr[] = {10, 20, 30, 40, 50};
    int *ptr = arr;

    printf("Array elements using pointer arithmetic:\n");
    for (int i = 0; i < 5; i++)
    {
        printf("*(ptr + %d) = %d\n", i, *(ptr + i));
    }

    printf("\nTraversing with pointer increment:\n");
    int *p = arr;
    while (p < arr + 5)
    {
        printf("%d ", *p);
        p++;
    }
    printf("\n");

    printf("\nTraversing backwards:\n");
    p = arr + 4;
    while (p >= arr)
    {
        printf("%d ", *p);
        p--;
    }
    printf("\n");

    printf("\nPointer difference:\n");
    int *start = arr;
    int *end = arr + 4;
    printf("Distance between start and end: %ld elements\n", end - start);

    printf("\nComparing pointers:\n");
    int *p1 = &arr[1];
    int *p2 = &arr[3];
    if (p1 < p2)
    {
        printf("p1 points to an earlier element\n");
    }

    printf("\nSize of pointer types:\n");
    printf("Size of int*: %zu bytes\n", sizeof(int *));
    printf("Size of char*: %zu bytes\n", sizeof(char *));
    printf("Size of double*: %zu bytes\n", sizeof(double *));

    char str[] = "Hello";
    char *cptr = str;
    printf("\nChar pointer arithmetic:\n");
    for (int i = 0; i < 5; i++)
    {
        printf("*(cptr + %d) = %c\n", i, *(cptr + i));
    }

    return 0;
}