#include <stdio.h>
#include <string.h>

#define MAX_STUDENTS 5

struct Student
{
    int id;
    char name[50];
    float marks;
};

int main()
{
    struct Student students[MAX_STUDENTS] = {
        {101, "Alice", 85.5},
        {102, "Bob", 92.0},
        {103, "Charlie", 78.5},
        {104, "Diana", 88.0},
        {105, "Eve", 95.5}};

    printf("All Students:\n");
    printf("---------------------------------\n");
    printf("%-5s %-20s %s\n", "ID", "Name", "Marks");
    printf("---------------------------------\n");
    for (int i = 0; i < MAX_STUDENTS; i++)
    {
        printf("%-5d %-20s %.2f\n", students[i].id, students[i].name, students[i].marks);
    }
    printf("---------------------------------\n");

    float total = 0;
    for (int i = 0; i < MAX_STUDENTS; i++)
    {
        total += students[i].marks;
    }
    printf("\nAverage marks: %.2f\n", total / MAX_STUDENTS);

    float maxMarks = students[0].marks;
    int topIndex = 0;
    for (int i = 1; i < MAX_STUDENTS; i++)
    {
        if (students[i].marks > maxMarks)
        {
            maxMarks = students[i].marks;
            topIndex = i;
        }
    }
    printf("Topper: %s with %.2f marks\n", students[topIndex].name, students[topIndex].marks);

    printf("\nSorting by marks (descending):\n");
    for (int i = 0; i < MAX_STUDENTS - 1; i++)
    {
        for (int j = 0; j < MAX_STUDENTS - i - 1; j++)
        {
            if (students[j].marks < students[j + 1].marks)
            {
                struct Student temp = students[j];
                students[j] = students[j + 1];
                students[j + 1] = temp;
            }
        }
    }

    printf("Rank\tName\t\t\tMarks\n");
    for (int i = 0; i < MAX_STUDENTS; i++)
    {
        printf("%d\t%-20s %.2f\n", i + 1, students[i].name, students[i].marks);
    }

    return 0;
}