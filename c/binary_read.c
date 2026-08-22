#include <stdio.h>

struct Record
{
    int id;
    char name[30];
    float score;
};

int main()
{
    FILE *fp = fopen("data.bin", "rb");

    if (fp == NULL)
    {
        printf("Failed to open file!\n");
        printf("Make sure 'data.bin' exists (run binary_write first).\n");
        return 1;
    }

    int numRecords;
    fread(&numRecords, sizeof(int), 1, fp);
    printf("Number of records: %d\n\n", numRecords);

    struct Record r;
    printf("Records:\n");
    printf("%-5s %-30s %s\n", "ID", "Name", "Score");
    printf("----------------------------------------\n");
    for (int i = 0; i < numRecords; i++)
    {
        fread(&r, sizeof(struct Record), 1, fp);
        printf("%-5d %-30s %.2f\n", r.id, r.name, r.score);
    }

    int singleNum;
    fread(&singleNum, sizeof(int), 1, fp);
    printf("\nSingle number: %d\n", singleNum);

    float singleFloat;
    fread(&singleFloat, sizeof(float), 1, fp);
    printf("Single float: %.5f\n", singleFloat);

    int arr[5];
    fread(arr, sizeof(int), 5, fp);
    printf("\nArray from file: ");
    for (int i = 0; i < 5; i++)
    {
        printf("%d ", arr[i]);
    }
    printf("\n");

    fclose(fp);

    return 0;
}