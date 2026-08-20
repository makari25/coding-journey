#include <stdio.h>

int main()
{
    int day;

    printf("Enter day number (1-7): ");
    scanf("%d", &day);

    switch (day)
    {
    case 1:
        printf("Monday\n");
        break;
    case 2:
        printf("Tuesday\n");
        break;
    case 3:
        printf("Wednesday\n");
        break;
    case 4:
        printf("Thursday\n");
        break;
    case 5:
        printf("Friday\n");
        break;
    case 6:
        printf("Saturday\n");
        break;
    case 7:
        printf("Sunday\n");
        break;
    default:
        printf("Invalid day number\n");
    }

    char grade;
    printf("\nEnter your grade (A-F): ");
    scanf(" %c", &grade);

    switch (grade)
    {
    case 'A':
    case 'a':
        printf("Excellent!\n");
        break;
    case 'B':
    case 'b':
        printf("Good!\n");
        break;
    case 'C':
    case 'c':
        printf("Average\n");
        break;
    case 'D':
    case 'd':
        printf("Below Average\n");
        break;
    default:
        printf("Fail\n");
    }

    return 0;
}