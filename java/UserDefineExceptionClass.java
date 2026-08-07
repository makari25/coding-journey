class InsufficientFundException extends Exception {
    private double amount;

    public InsufficientFundException(double amount) {
        this.amount = amount;
    }

    public double getAmount() {
        return amount;
    }
}

class CheckingAccount {
    private double balance;

    public void deposit(double amount) {
        balance += amount;
    }

    public void withdraw(double amount) throws InsufficientFundException {
        if (amount <= balance) {
            balance -= amount;
        } else {
            double needs = amount - balance;
            throw new InsufficientFundException(needs);
        }
    }

    public double getBalance() {
        return balance;
    }
}

public class UserDefineExceptionClass {
    public static void main(String[] args) {
        CheckingAccount c = new CheckingAccount();
        System.out.println("\nDepositing $500...");
        c.deposit(500.00);

        try {
            System.out.println("\nWithdrawing $100...");
            c.withdraw(100.00);
            System.out.println("Remaining Balance: $" + c.getBalance());

            System.out.println("\nWithdrawing $600...");
            c.withdraw(600.00);
        } catch (InsufficientFundException e) {
            System.out.println("Sorry, but you have insufficient funds in your account.");
            System.out.println("You are short by: $" + e.getAmount());
            e.printStackTrace();
        }
    }
}
