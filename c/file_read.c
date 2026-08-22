#include <stdio.h>

int main()
{
    FILE *fp = fopen("output.txt", "r");

    if (fp == NULL)
    {
        printf("Failed to open file!\n");
        printf("Make sure 'output.txt' exists.\n");
        return 1;
    }

    printf("Reading character by character:\n");
    char ch;
    while ((ch = fgetc(fp)) != EOF)
    {
        putchar(ch);
    }

    rewind(fp);

    printf("\n\nReading line by line:\n");
    char line[256];
    int lineNum = 1;
    while (fgets(line, sizeof(line), fp) != NULL)
    {
        printf("Line %d: %s", lineNum, line);
        lineNum++;
    }

    rewind(fp);

    printf("\nReading with fscanf:\n");
    char str[100];
    int num;
    float f;
    fscanf(fp, "%s", str);
    printf("String: %s\n", str);
    fscanf(fp, "%s", str);
    printf("String: %s\n", str);
    fscanf(fp, "%s %s %s %d", str, str, str, &num);
    printf("Number: %d\n", num);
    fscanf(fp, "%s %s %f", str, str, &f);
    printf("Float: %.2f\n", f);

    fclose(fp);

    return 0;
}