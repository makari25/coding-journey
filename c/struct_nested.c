#include <stdio.h>
#include <string.h>

struct Date
{
    int day;
    int month;
    int year;
};

struct Address
{
    char street[100];
    char city[50];
    char state[50];
    int zip;
};

struct Employee
{
    int id;
    char name[50];
    struct Date birthDate;
    struct Date joinDate;
    struct Address address;
    float salary;
};

void printDate(struct Date d)
{
    printf("%02d/%02d/%d", d.day, d.month, d.year);
}

int main()
{
    struct Employee emp1;

    emp1.id = 1001;
    strcpy(emp1.name, "John Smith");
    emp1.birthDate.day = 15;
    emp1.birthDate.month = 6;
    emp1.birthDate.year = 1990;
    emp1.joinDate.day = 1;
    emp1.joinDate.month = 3;
    emp1.joinDate.year = 2020;
    strcpy(emp1.address.street, "123 Main Street");
    strcpy(emp1.address.city, "New York");
    strcpy(emp1.address.state, "NY");
    emp1.address.zip = 10001;
    emp1.salary = 75000.00;

    printf("Employee Information:\n");
    printf("ID: %d\n", emp1.id);
    printf("Name: %s\n", emp1.name);
    printf("Birth Date: ");
    printDate(emp1.birthDate);
    printf("\nJoin Date: ");
    printDate(emp1.joinDate);
    printf("\nAddress: %s, %s, %s - %d\n", emp1.address.street, emp1.address.city, emp1.address.state, emp1.address.zip);
    printf("Salary: $%.2f\n", emp1.salary);

    struct Employee emp2 = {
        1002,
        "Jane Doe",
        {22, 11, 1988},
        {15, 7, 2019},
        {"456 Oak Avenue", "Los Angeles", "CA", 90001},
        82000.00};

    printf("\nEmployee 2:\n");
    printf("ID: %d\n", emp2.id);
    printf("Name: %s\n", emp2.name);
    printf("City: %s\n", emp2.address.city);

    return 0;
}