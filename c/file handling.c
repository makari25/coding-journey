#include <stdio.h>
#include <stdlib.h>

int main() {
    char *filename = "output.txt";
    
    // --- WRITE FILE ---
    FILE *fptr = fopen(filename, "w"); // "w" mode overwrites file
    if(fptr == NULL) {
        printf("Error opening file for writing.\n");
        return 1;
    }
    
    fprintf(fptr, "First Line: Hello C Programming.\n");
    fprintf(fptr, "Second Line: File I/O is easy.\n");
    fclose(fptr); // MUST close after writing
    printf("File written successfully.\n");

    // --- READ FILE ---
    char buffer[255];
    fptr = fopen(filename, "r");
    if(fptr == NULL) {
        printf("Error opening file for reading.\n");
        return 1;
    }

    printf("\nReading File Content:\n");
    // fgets reads line by line until EOF (End Of File)
    while(fgets(buffer, 255, fptr) != NULL) {
        printf("%s", buffer);
    }
    
    fclose(fptr);
    return 0;
}