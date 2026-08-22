#include <stdio.h>

struct Student
{
    char name[50];
    int age;
    float marks;
};

struct Point
{
    int x;
    int y;
};

int main()
{
    struct Student s1;
    strcpy(s1.name, "Alice");
    s1.age = 20;
    s1.marks = 85.5;

    printf("Student Details:\n");
    printf("Name: %s\n", s1.name);
    printf("Age: %d\n", s1.age);
    printf("Marks: %.2f\n", s1.marks);

    struct Student s2 = {"Bob", 21, 92.0};
    printf("\nStudent 2:\n");
    printf("Name: %s\n", s2.name);
    printf("Age: %d\n", s2.age);
    printf("Marks: %.2f\n", s2.marks);

    struct Point p1 = {10, 20};
    struct Point p2 = {30, 40};

    printf("\nPoint 1: (%d, %d)\n", p1.x, p1.y);
    printf("Point 2: (%d, %d)\n", p2.x, p2.y);

    struct Point p3;
    p3.x = p1.x + p2.x;
    p3.y = p1.y + p2.y;
    printf("Sum: (%d, %d)\n", p3.x, p3.y);

    printf("\nSize of struct Student: %zu bytes\n", sizeof(struct Student));
    printf("Size of struct Point: %zu bytes\n", sizeof(struct Point));

    struct Student s3 = s1;
    printf("\nCopied student: %s\n", s3.name);

    return 0;
}