#include <stdio.h>
#include <stdlib.h>

int main() {
    int n = 5;

    // --- MALLOC ---
    // Allocates memory but does NOT initialize (contains garbage values)
    int *arr_malloc = (int*)malloc(n * sizeof(int));
    printf("=== MALLOC (Garbage Values) ===\n");
    for(int i = 0; i < n; i++) {
        printf("arr_malloc[%d] = %d\n", i, arr_malloc[i]);
    }

    // --- CALLOC ---
    // Allocates memory AND initializes all elements to 0
    int *arr_calloc = (int*)calloc(n, sizeof(int));
    printf("\n=== CALLOC (Initialized to Zero) ===\n");
    for(int i = 0; i < n; i++) {
        printf("arr_calloc[%d] = %d\n", i, arr_calloc[i]);
    }

    // --- FILLING DATA ---
    for(int i = 0; i < n; i++) {
        arr_calloc[i] = (i + 1) * 10;
    }

    // --- REALLOC ---
    // Resizing the array (growing it)
    int new_size = 8;
    int *arr_realloc = (int*)realloc(arr_calloc, new_size * sizeof(int));
    
    if (arr_realloc != NULL) {
        arr_calloc = arr_realloc; // Update pointer
        
        // Fill new slots
        for(int i = n; i < new_size; i++) {
            arr_calloc[i] = 99; 
        }

        printf("\n=== REALLOC (Resized to 8) ===\n");
        for(int i = 0; i < new_size; i++) {
            printf("arr_realloc[%d] = %d\n", i, arr_calloc[i]);
        }
    }

    // --- FREE ---
    // Always release memory
    free(arr_malloc);
    free(arr_calloc); // Frees the reallocated block

    return 0;
}