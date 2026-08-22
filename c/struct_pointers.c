#include <stdio.h>
#include <string.h>

struct Student
{
    char name[50];
    int age;
    float marks;
};

void modifyStudent(struct Student *s)
{
    s->age = 25;
    s->marks = 95.0;
}

struct Student *createStudent(char *name, int age, float marks)
{
    struct Student *s = (struct Student *)malloc(sizeof(struct Student));
    if (s != NULL)
    {
        strcpy(s->name, name);
        s->age = age;
        s->marks = marks;
    }
    return s;
}

int main()
{
    struct Student s1 = {"Alice", 20, 85.5};
    struct Student *ptr = &s1;

    printf("Using arrow operator:\n");
    printf("Name: %s\n", ptr->name);
    printf("Age: %d\n", ptr->age);
    printf("Marks: %.2f\n", ptr->marks);

    printf("\nUsing dereference and dot:\n");
    printf("Name: %s\n", (*ptr).name);
    printf("Age: %d\n", (*ptr).age);

    modifyStudent(ptr);
    printf("\nAfter modification:\n");
    printf("Age: %d\n", s1.age);
    printf("Marks: %.2f\n", s1.marks);

    printf("\nDynamically allocated struct:\n");
    struct Student *s2 = createStudent("Bob", 22, 78.5);
    if (s2 != NULL)
    {
        printf("Name: %s\n", s2->name);
        printf("Age: %d\n", s2->age);
        printf("Marks: %.2f\n", s2->marks);
        free(s2);
    }

    printf("\nArray of struct pointers:\n");
    struct Student *students[3];
    students[0] = createStudent("Charlie", 21, 88.0);
    students[1] = createStudent("Diana", 23, 91.5);
    students[2] = createStudent("Eve", 20, 76.0);

    for (int i = 0; i < 3; i++)
    {
        printf("%s: %.2f\n", students[i]->name, students[i]->marks);
        free(students[i]);
    }

    return 0;
}