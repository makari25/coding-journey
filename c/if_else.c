#include <stdio.h>

int main()
{
    int number;

    printf("Enter a number: ");
    scanf("%d", &number);

    if (number > 0)
    {
        printf("%d is positive\n", number);
    }
    else if (number < 0)
    {
        printf("%d is negative\n", number);
    }
    else
    {
        printf("%d is zero\n", number);
    }

    int age;
    printf("\nEnter your age: ");
    scanf("%d", &age);

    if (age >= 18)
    {
        printf("You are an adult\n");
        if (age >= 65)
        {
            printf("You are a senior citizen\n");
        }
    }
    else if (age >= 13)
    {
        printf("You are a teenager\n");
    }
    else
    {
        printf("You are a child\n");
    }

    return 0;
}