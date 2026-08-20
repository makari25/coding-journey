#include <stdio.h>
#include <string.h>

// 1. ENUM: Named integer constants
typedef enum {
    GRADE_A,
    GRADE_B,
    GRADE_C,
    GRADE_F
} GradeLevel;

// 2. STRUCT: Grouping different data types
// 3. TYPEDEF: Creating an alias "Student" for "struct Student"
typedef struct {
    int id;
    char name[50];
    float percentage;
    GradeLevel grade;
} Student;

int main() {
    // Initializing a struct
    Student s1;
    s1.id = 101;
    strcpy(s1.name, "Alice");
    s1.percentage = 85.5;

    // Determining Enum value using Ternary/If
    if (s1.percentage >= 90) s1.grade = GRADE_A;
    else if (s1.percentage >= 75) s1.grade = GRADE_B;
    else s1.grade = GRADE_C;

    // Accessing members
    printf("ID: %d\n", s1.id);
    printf("Name: %s\n", s1.name);
    printf("Grade: %d (0=A, 1=B...)\n", s1.grade);

    // Array of Structs
    Student class[2];
    class[0] = s1;
    class[1].id = 102;
    strcpy(class[1].name, "Bob");
    
    printf("\n--- Class List ---\n");
    for(int i = 0; i < 2; i++) {
        printf("%s (ID: %d)\n", class[i].name, class[i].id);
    }

    return 0;
}