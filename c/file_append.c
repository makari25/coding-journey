#include <stdio.h>
#include <string.h>

int main()
{
    FILE *fp = fopen("output.txt", "a");

    if (fp == NULL)
    {
        printf("Failed to open file!\n");
        return 1;
    }

    fprintf(fp, "\n--- Appended Content ---\n");
    fprintf(fp, "This line was appended.\n");
    fprintf(fp, "Current time: %s", __TIME__);
    fprintf(fp, "Compiled on: %s\n", __DATE__);

    fclose(fp);

    printf("Content appended successfully!\n");

    printf("\nReading full file after append:\n");
    fp = fopen("output.txt", "r");
    if (fp != NULL)
    {
        char ch;
        while ((ch = fgetc(fp)) != EOF)
        {
            putchar(ch);
        }
        fclose(fp);
    }

    return 0;
} 