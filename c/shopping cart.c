#include <stdio.h>
#include <stdlib.h>

typedef struct {
    char name[30];
    float price;
} Item;

int main() {
    Item *cart = NULL;
    int count = 0;
    char choice;
    float total = 0;

    do {
        // Resize memory to fit one more Item
        Item *temp = realloc(cart, (count + 1) * sizeof(Item));
        if (!temp) { printf("Memory Error\n"); return 1; }
        cart = temp;

        printf("Enter item name: ");
        scanf("%s", cart[count].name);
        printf("Enter item price: ");
        scanf("%f", &cart[count].price);
        
        count++;
        printf("Add another? (y/n): ");
        scanf(" %c", &choice); // Space consumes newline
    } while (choice == 'y' || choice == 'Y');

    printf("\n--- RECEIPT ---\n");
    for (int i = 0; i < count; i++) {
        printf("%s: $%.2f\n", cart[i].name, cart[i].price);
        total += cart[i].price;
    }
    printf("---------------\n");
    printf("TOTAL: $%.2f\n", total);

    free(cart);
    return 0;
}