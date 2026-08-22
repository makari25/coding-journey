#include <stdio.h>

typedef enum
{
    MENU_ADD,
    MENU_SUBTRACT,
    MENU_MULTIPLY,
    MENU_DIVIDE,
    MENU_EXIT
} MenuOption;

typedef enum
{
    STATE_IDLE,
    STATE_RUNNING,
    STATE_PAUSED,
    STATE_STOPPED
} State;

const char *getStateName(State s)
{
    switch (s)
    {
    case STATE_IDLE:
        return "Idle";
    case STATE_RUNNING:
        return "Running";
    case STATE_PAUSED:
        return "Paused";
    case STATE_STOPPED:
        return "Stopped";
    default:
        return "Unknown";
    }
}

int main()
{
    printf("Calculator using enum and switch:\n\n");

    int choice;
    do
    {
        printf("Menu:\n");
        printf("0. Add\n");
        printf("1. Subtract\n");
        printf("2. Multiply\n");
        printf("3. Divide\n");
        printf("4. Exit\n");
        printf("Enter choice: ");
        scanf("%d", &choice);

        if (choice < 0 || choice > 4)
        {
            printf("Invalid choice!\n");
            continue;
        }

        MenuOption option = (MenuOption)choice;

        switch (option)
        {
        case MENU_ADD:
        {
            int a, b;
            printf("Enter two numbers: ");
            scanf("%d %d", &a, &b);
            printf("Result: %d\n", a + b);
            break;
        }
        case MENU_SUBTRACT:
        {
            int a, b;
            printf("Enter two numbers: ");
            scanf("%d %d", &a, &b);
            printf("Result: %d\n", a - b);
            break;
        }
        case MENU_MULTIPLY:
        {
            int a, b;
            printf("Enter two numbers: ");
            scanf("%d %d", &a, &b);
            printf("Result: %d\n", a * b);
            break;
        }
        case MENU_DIVIDE:
        {
            int a, b;
            printf("Enter two numbers: ");
            scanf("%d %d", &a, &b);
            if (b != 0)
            {
                printf("Result: %.2f\n", (float)a / b);
            }
            else
            {
                printf("Error: Division by zero!\n");
            }
            break;
        }
        case MENU_EXIT:
            printf("Exiting...\n");
            break;
        }

    } while (choice != MENU_EXIT);

    printf("\nState machine example:\n");
    State currentState = STATE_IDLE;
    printf("Current state: %s\n", getStateName(currentState));

    currentState = STATE_RUNNING;
    printf("Current state: %s\n", getStateName(currentState));

    currentState = STATE_PAUSED;
    printf("Current state: %s\n", getStateName(currentState));

    currentState = STATE_STOPPED;
    printf("Current state: %s\n", getStateName(currentState));

    return 0;
}