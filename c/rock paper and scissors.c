#include <stdio.h>
#include <stdlib.h>
#include <time.h>

int main() {
    srand(time(NULL)); // Seed randomizer
    char *choices[] = {"Rock", "Paper", "Scissors"};
    int player, computer;

    printf("Enter choice (0:Rock, 1:Paper, 2:Scissors): ");
    scanf("%d", &player);

    if (player < 0 || player > 2) {
        printf("Invalid choice.\n");
        return 0;
    }

    computer = rand() % 3; // 0, 1, or 2

    printf("You chose: %s\n", choices[player]);
    printf("Computer chose: %s\n", choices[computer]);

    // Game Logic
    if (player == computer) {
        printf("It's a DRAW!\n");
    } 
    else if ((player == 0 && computer == 2) || 
             (player == 1 && computer == 0) || 
             (player == 2 && computer == 1)) {
        printf("You WIN!\n");
    } 
    else {
        printf("Computer WINS!\n");
    }

    return 0;
}