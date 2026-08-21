#include <stdio.h>

void modifyValue(int *ptr)
{
    *ptr = 100;
    printf("Inside modifyValue: *ptr = %d\n", *ptr);
}

void swap(int *a, int *b)
{
    int temp = *a;
    *a = *b;
    *b = temp;
    printf("Inside swap: *a = %d, *b = %d\n", *a, *b);
}

void getMinMax(int arr[], int size, int *min, int *max)
{
    *min = arr[0];
    *max = arr[0];
    for (int i = 1; i < size; i++)
    {
        if (arr[i] < *min)
        {
            *min = arr[i];
        }
        if (arr[i] > *max)
        {
            *max = arr[i];
        }
    }
}

int main()
{
    int num = 50;
    printf("Before modifyValue: num = %d\n", num);
    modifyValue(&num);
    printf("After modifyValue: num = %d\n", num);

    printf("\n");
    int x = 10, y = 20;
    printf("Before swap: x = %d, y = %d\n", x, y);
    swap(&x, &y);
    printf("After swap: x = %d, y = %d\n", x, y);

    printf("\nFinding min and max using pointers:\n");
    int arr[] = {34, 12, 56, 78, 23, 9, 45};
    int min, max;
    getMinMax(arr, 7, &min, &max);
    printf("Array: ");
    for (int i = 0; i < 7; i++)
    {
        printf("%d ", arr[i]);
    }
    printf("\nMinimum: %d\n", min);
    printf("Maximum: %d\n", max);

    return 0;
}