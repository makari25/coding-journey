#include <stdio.h>

float balance = 1000.00; // Initial balance

void deposit(float amount) {
    if (amount > 0) {
        balance += amount;
        printf("Deposited $%.2f. New Balance: $%.2f\n", amount, balance);
    } else {
        printf("Invalid amount.\n");
    }
}

void withdraw(float amount) {
    if (amount > balance) {
        printf("Insufficient funds! Balance: $%.2f\n", balance);
    } else if (amount > 0) {
        balance -= amount;
        printf("Withdrew $%.2f. New Balance: $%.2f\n", amount, balance);
    }
}

int main() {
    int choice;
    float amount;

    while (1) {
        printf("\n=== BANK MENU ===\n");
        printf("1. Check Balance\n2. Deposit\n3. Withdraw\n4. Exit\n");
        printf("Choose: ");
        scanf("%d", &choice);

        switch(choice) {
            case 1:
                printf("Current Balance: $%.2f\n", balance);
                break;
            case 2:
                printf("Enter amount to deposit: ");
                scanf("%f", &amount);
                deposit(amount);
                break;
            case 3:
                printf("Enter amount to withdraw: ");
                scanf("%f", &amount);
                withdraw(amount);
                break;
            case 4:
                printf("Exiting...\n");
                return 0;
            default:
                printf("Invalid choice.\n");
        }
    }
}