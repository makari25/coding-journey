#include <stdio.h>

int main()
{
    printf("Break example - Find first multiple of 7:\n");
    for (int i = 1; i <= 100; i++)
    {
        if (i % 7 == 0)
        {
            printf("First multiple of 7: %d\n", i);
            break;
        }
    }

    printf("\nContinue example - Skip multiples of 3:\n");
    for (int i = 1; i <= 20; i++)
    {
        if (i % 3 == 0)
        {
            continue;
        }
        printf("%d ", i);
    }
    printf("\n");

    printf("\nBreak in nested loop:\n");
    for (int i = 1; i <= 3; i++)
    {
        for (int j = 1; j <= 5; j++)
        {
            if (j == 4)
            {
                break;
            }
            printf("(%d,%d) ", i, j);
        }
        printf("\n");
    }

    printf("\nContinue in while loop - Print odd numbers:\n");
    int num = 1;
    while (num <= 10)
    {
        num++;
        if (num % 2 == 0)
        {
            continue;
        }
        printf("%d ", num);
    }
    printf("\n");

    return 0;
}