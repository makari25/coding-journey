#include <stdio.h>
#include <stdlib.h>

typedef struct
{
    int *data;
    int size;
    int capacity;
} DynamicArray;

DynamicArray createArray(int initialCapacity)
{
    DynamicArray arr;
    arr.data = (int *)malloc(initialCapacity * sizeof(int));
    arr.size = 0;
    arr.capacity = initialCapacity;
    return arr;
}

void pushBack(DynamicArray *arr, int value)
{
    if (arr->size >= arr->capacity)
    {
        arr->capacity *= 2;
        arr->data = (int *)realloc(arr->data, arr->capacity * sizeof(int));
    }
    arr->data[arr->size] = value;
    arr->size++;
}

void insertAt(DynamicArray *arr, int index, int value)
{
    if (index < 0 || index > arr->size)
    {
        return;
    }
    if (arr->size >= arr->capacity)
    {
        arr->capacity *= 2;
        arr->data = (int *)realloc(arr->data, arr->capacity * sizeof(int));
    }
    for (int i = arr->size; i > index; i--)
    {
        arr->data[i] = arr->data[i - 1];
    }
    arr->data[index] = value;
    arr->size++;
}

void removeAt(DynamicArray *arr, int index)
{
    if (index < 0 || index >= arr->size)
    {
        return;
    }
    for (int i = index; i < arr->size - 1; i++)
    {
        arr->data[i] = arr->data[i + 1];
    }
    arr->size--;
}

void freeArray(DynamicArray *arr)
{
    free(arr->data);
    arr->data = NULL;
    arr->size = 0;
    arr->capacity = 0;
}

void printArray(DynamicArray *arr)
{
    printf("[");
    for (int i = 0; i < arr->size; i++)
    {
        printf("%d", arr->data[i]);
        if (i < arr->size - 1)
        {
            printf(", ");
        }
    }
    printf("] (size: %d, capacity: %d)\n", arr->size, arr->capacity);
}

int main()
{
    DynamicArray arr = createArray(2);

    printf("Adding elements:\n");
    pushBack(&arr, 10);
    printArray(&arr);
    pushBack(&arr, 20);
    printArray(&arr);
    pushBack(&arr, 30);
    printArray(&arr);
    pushBack(&arr, 40);
    printArray(&arr);
    pushBack(&arr, 50);
    printArray(&arr);

    printf("\nInserting at index 2:\n");
    insertAt(&arr, 2, 25);
    printArray(&arr);

    printf("\nRemoving at index 0:\n");
    removeAt(&arr, 0);
    printArray(&arr);

    printf("\nRemoving at last index:\n");
    removeAt(&arr, arr.size - 1);
    printArray(&arr);

    freeArray(&arr);
    printf("\nArray freed\n");

    return 0;
}