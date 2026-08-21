#include <stdio.h>

int main()
{
    int arr[5] = {10, 20, 30, 40, 50};

    printf("Array elements:\n");
    for (int i = 0; i < 5; i++)
    {
        printf("arr[%d] = %d\n", i, arr[i]);
    }

    printf("\nSum of array elements:\n");
    int sum = 0;
    for (int i = 0; i < 5; i++)
    {
        sum += arr[i];
    }
    printf("Sum = %d\n", sum);

    printf("\nFinding maximum element:\n");
    int max = arr[0];
    for (int i = 1; i < 5; i++)
    {
        if (arr[i] > max)
        {
            max = arr[i];
        }
    }
    printf("Maximum = %d\n", max);

    printf("\nReversing the array:\n");
    int start = 0, end = 4;
    while (start < end)
    {
        int temp = arr[start];
        arr[start] = arr[end];
        arr[end] = temp;
        start++;
        end--;
    }
    printf("Reversed array:\n");
    for (int i = 0; i < 5; i++)
    {
        printf("%d ", arr[i]);
    }
    printf("\n");

    printf("\nArray initialized to zero:\n");
    int zeros[5] = {0};
    for (int i = 0; i < 5; i++)
    {
        printf("%d ", zeros[i]);
    }
    printf("\n");

    return 0;
}