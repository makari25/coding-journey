#include <stdio.h>
#include <stdlib.h>

int main(int argc, char *argv[])
{
    printf("Number of arguments: %d\n", argc);
    printf("Program name: %s\n", argv[0]);

    if (argc > 1)
    {
        printf("\nArguments:\n");
        for (int i = 1; i < argc; i++)
        {
            printf("argv[%d] = %s\n", i, argv[i]);
        }
    }
    else
    {
        printf("\nNo additional arguments provided.\n");
        printf("Usage: %s <arg1> <arg2> ...\n", argv[0]);
    }

    if (argc >= 3)
    {
        int num1 = atoi(argv[1]);
        int num2 = atoi(argv[2]);
        printf("\nSum of %d and %d = %d\n", num1, num2, num1 + num2);
    }

    printf("\nFlags example:\n");
    for (int i = 1; i < argc; i++)
    {
        if (argv[i][0] == '-')
        {
            printf("Flag: %s\n", argv[i]);
            if (argv[i][1] == 'h')
            {
                printf("  Help: Display this message\n");
            }
            else if (argv[i][1] == 'v')
            {
                printf("  Version: 1.0.0\n");
            }
        }
    }

    return 0;
}