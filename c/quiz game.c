#include <stdio.h>

typedef struct {
    char question[100];
    char options[3][20];
    int correctAnswer; // 1, 2, or 3
} Quiz;

int main() {
    int score = 0;
    int answer;

    Quiz questions[] = {
        {"Capital of France?", {"London", "Paris", "Berlin"}, 2},
        {"2 + 2 * 2 = ?", {"8", "6", "4"}, 2},
        {"C Language Creator?", {"Dennis Ritchie", "Bill Gates", "James Gosling"}, 1}
    };

    int total = sizeof(questions) / sizeof(questions[0]);

    for (int i = 0; i < total; i++) {
        printf("\nQ%d: %s\n", i + 1, questions[i].question);
        for (int j = 0; j < 3; j++) {
            printf("%d. %s  ", j + 1, questions[i].options[j]);
        }
        printf("\nYour answer: ");
        scanf("%d", &answer);

        if (answer == questions[i].correctAnswer) {
            printf("Correct!\n");
            score++;
        } else {
            printf("Wrong! Correct was %d.\n", questions[i].correctAnswer);
        }
    }

    printf("\nFinal Score: %d/%d\n", score, total);
    return 0;
}