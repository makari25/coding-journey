// 23_Properties.cs
using System;

namespace PropertiesApp
{
    class Person
    {
        // Auto-implemented property
        public string FirstName { get; set; }
        
        // Read-only auto property
        public string LastName { get; }
        
        // Init-only property (C# 9+)
        public string Email { get; init; }
        
        // Property with backing field
        private int _age;
        public int Age
        {
            get { return _age; }
            set
            {
                if (value >= 0 && value <= 150)
                {
                    _age = value;
                }
                else
                {
                    throw new ArgumentException("Invalid age");
                }
            }
        }
        
        // Computed property (no backing field)
        public string FullName => $"{FirstName} {LastName}";
        
        // Required property (C# 11+)
        public required string IdNumber { get; init; }
        
        // Constructor
        public Person(string firstName, string lastName, string idNumber)
        {
            FirstName = firstName;
            LastName = lastName;
            IdNumber = idNumber;
        }
    }
    
    // Expression-bodied properties
    class Circle
    {
        public double Radius { get; set; }
        
        public double Area => Math.PI * Radius * Radius;
        public double Circumference => 2 * Math.PI * Radius;
    }
    
    // Property with private set
    class BankAccount
    {
        public string AccountNumber { get; }
        public decimal Balance { get; private set; }
        
        public BankAccount(string accountNumber, decimal initialBalance)
        {
            AccountNumber = accountNumber;
            Balance = initialBalance;
        }
        
        public void Deposit(decimal amount)
        {
            if (amount > 0)
            {
                Balance += amount;
            }
        }
        
        public bool Withdraw(decimal amount)
        {
            if (amount > 0 && amount <= Balance)
            {
                Balance -= amount;
                return true;
            }
            return false;
        }
    }
    
    class Program
    {
        static void Main(string[] args)
        {
            // Auto properties
            Person person = new Person("John", "Doe", "ID123")
            {
                Email = "john@example.com"
            };
            
            person.FirstName = "Jane";
            // person.LastName = "Smith"; // Error - read-only
            // person.Email = "new@example.com"; // Error - init only (outside constructor/init)
            
            Console.WriteLine($"Full name: {person.FullName}");
            
            // Property with validation
            person.Age = 30;
            // person.Age = -5; // Throws exception
            
            // Computed property
            Circle circle = new Circle { Radius = 5 };
            Console.WriteLine($"Area: {circle.Area}");
            Console.WriteLine($"Circumference: {circle.Circumference}");
            
            // Private set
            BankAccount account = new BankAccount("ACC001", 1000);
            account.Deposit(500);
            account.Withdraw(200);
            // account.Balance = 1000000; // Error - private set
            Console.WriteLine($"Balance: {account.Balance}");
        }
    }
}
