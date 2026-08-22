#include <stdio.h>

int main()
{
    FILE *fp = fopen("output.txt", "w");

    if (fp == NULL)
    {
        printf("Failed to open file!\n");
        return 1;
    }

    fprintf(fp, "Hello, File!\n");
    fprintf(fp, "This is C file handling.\n");
    fprintf(fp, "Number: %d\n", 42);
    fprintf(fp, "Float: %.2f\n", 3.14);

    fputc('A', fp);
    fputc('\n', fp);

    fputs("Using fputs function\n", fp);

    fclose(fp);

    printf("File written successfully!\n");
    printf("Check 'output.txt' in the same directory.\n");

    return 0;
}