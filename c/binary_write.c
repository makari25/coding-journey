#include <stdio.h>

struct Record
{
    int id;
    char name[30];
    float score;
};

int main()
{
    struct Record records[3] = {
        {1, "Alice", 85.5},
        {2, "Bob", 92.0},
        {3, "Charlie", 78.5}};

    FILE *fp = fopen("data.bin", "wb");

    if (fp == NULL)
    {
        printf("Failed to open file!\n");
        return 1;
    }

    int numRecords = 3;
    fwrite(&numRecords, sizeof(int), 1, fp);

    for (int i = 0; i < 3; i++)
    {
        fwrite(&records[i], sizeof(struct Record), 1, fp);
    }

    int singleNum = 100;
    fwrite(&singleNum, sizeof(int), 1, fp);

    float singleFloat = 3.14159f;
    fwrite(&singleFloat, sizeof(float), 1, fp);

    int arr[] = {10, 20, 30, 40, 50};
    fwrite(arr, sizeof(int), 5, fp);

    fclose(fp);

    printf("Binary file written successfully!\n");
    printf("File: data.bin\n");

    return 0;
}