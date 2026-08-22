#include <stdio.h>

enum Day
{
    SUNDAY,
    MONDAY,
    TUESDAY,
    WEDNESDAY,
    THURSDAY,
    FRIDAY,
    SATURDAY
};

enum Month
{
    JAN = 1,
    FEB,
    MAR,
    APR,
    MAY,
    JUN,
    JUL,
    AUG,
    SEP,
    OCT,
    NOV,
    DEC
};

enum Status
{
    SUCCESS = 0,
    FAILURE = -1,
    PENDING = 1,
    UNKNOWN = 99
};

enum Color
{
    RED = 10,
    GREEN = 20,
    BLUE = 30
};

int main()
{
    enum Day today = WEDNESDAY;
    printf("Today is day number: %d\n", today);

    if (today == SUNDAY || today == SATURDAY)
    {
        printf("It's a weekend!\n");
    }
    else
    {
        printf("It's a weekday!\n");
    }

    printf("\nMonths:\n");
    enum Month m;
    for (m = JAN; m <= DEC; m++)
    {
        printf("Month %d\n", m);
    }

    printf("\nStatus codes:\n");
    printf("SUCCESS = %d\n", SUCCESS);
    printf("FAILURE = %d\n", FAILURE);
    printf("PENDING = %d\n", PENDING);
    printf("UNKNOWN = %d\n", UNKNOWN);

    enum Color c = GREEN;
    printf("\nColor value: %d\n", c);

    printf("\nUsing enum with switch:\n");
    switch (today)
    {
    case MONDAY:
        printf("Start of work week\n");
        break;
    case FRIDAY:
        printf("End of work week\n");
        break;
    case SUNDAY:
    case SATURDAY:
        printf("Weekend!\n");
        break;
    default:
        printf("Midweek day\n");
    }

    printf("\nSize of enum: %zu bytes\n", sizeof(enum Day));

    return 0;
}