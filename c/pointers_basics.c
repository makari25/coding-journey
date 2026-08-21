#include <stdio.h>

int main()
{
    int num = 42;
    int *ptr = &num;

    printf("Value of num: %d\n", num);
    printf("Address of num: %p\n", (void *)&num);
    printf("Value of ptr: %p\n", (void *)ptr);
    printf("Value pointed by ptr: %d\n", *ptr);
    printf("Address of ptr: %p\n", (void *)&ptr);

    *ptr = 100;
    printf("\nAfter *ptr = 100:\n");
    printf("Value of num: %d\n", num);

    int **ptr2 = &ptr;
    printf("\nDouble pointer:\n");
    printf("Value of ptr2: %p\n", (void *)ptr2);
    printf("Value of *ptr2: %p\n", (void *)*ptr2);
    printf("Value of **ptr2: %d\n", **ptr2);

    int *null_ptr = NULL;
    printf("\nNULL pointer value: %p\n", (void *)null_ptr);

    int x = 10, y = 20;
    int *p1 = &x, *p2 = &y;
    printf("\nBefore swap via pointers: *p1 = %d, *p2 = %d\n", *p1, *p2);
    int temp = *p1;
    *p1 = *p2;
    *p2 = temp;
    printf("After swap via pointers: *p1 = %d, *p2 = %d\n", *p1, *p2);

    return 0;
}