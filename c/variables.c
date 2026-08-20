#include <stdio.h>
int main ()
{
    int age = 25;
    float height = 5.9f;
    double salary = 500000.050;
    char grade =  'A';
    char name[] = "Lukas";

    printf("Age : %d\n", age);
    printf("Height : %.2f\n", height);
    printf("Salary: %.2lf\n", salary);
    printf("Grade: %c\n", grade);
    printf("Name: %s\n", name);

    printf("Size of int: %zu bytes\n", sizeof(int));
    printf("Size of float: %zu bytes\n", sizeof(float));
    printf("Size of double: %zu bytes\n", sizeof(double));
    printf("Size of char: %zu bytes\n", sizeof(char));

    return 0;
} //gcc variables.c -o variables && variables.exe