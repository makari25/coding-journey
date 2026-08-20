#include <stdio.h>

int main() {
    // --- STANDARD ARRAYS ---
    int arr[5] = {10, 20, 30, 40, 50};
    
    printf("=== Array Indexing ===\n");
    for(int i = 0; i < 5; i++) {
        printf("arr[%d] = %d\n", i, arr[i]);
    }

    // --- POINTERS & ARITHMETIC ---
    int *ptr = arr; // Pointer points to the first element of array
    
    printf("\n=== Pointer Arithmetic ===\n");
    printf("Value at ptr: %d\n", *ptr);      // 10
    printf("Value at ptr+1: %d\n", *(ptr+1)); // 20 (moves by sizeof(int))
    printf("Address of arr[0]: %p\n", (void*)&arr[0]);
    printf("Address in ptr:   %p\n", (void*)ptr);

    // --- MULTI-DIMENSIONAL ARRAYS ---
    int matrix[2][2] = { {1, 2}, {3, 4} };
    printf("\n=== 2D Array ===\n");
    for(int i = 0; i < 2; i++) {
        for(int j = 0; j < 2; j++) {
            printf("%d ", matrix[i][j]);
        }
        printf("\n");
    }

    return 0;
}