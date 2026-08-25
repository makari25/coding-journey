// 21_Records.cs
using System;

namespace RecordsApp
{
    // Positional record
    record Person(string Name, int Age);
    
    // Record with additional members
    record Employee(string Name, int Age, string Department) : Person(Name, Age)
    {
        public double Salary { get; init; }
        
        public string GetInfo()
        {
            return $"{Name} works in {Department}";
        }
    }
    
    // Record struct (C# 10+)
    record struct Point(double X, double Y);
    
    // Record with custom equality
    record Product
    {
        public string Name { get; init; }
        public decimal Price { get; init; }
        
        public Product(string name, decimal price)
        {
            Name = name;
            Price = price;
        }
    }
    
    class Program
    {
        static void Main(string[] args)
        {
            // Create records
            Person person1 = new Person("Alice", 30);
            Person person2 = new Person("Alice", 30);
            Person person3 = person1 with { Age = 31 };
            
            // Value-based equality (same values = equal)
            Console.WriteLine($"person1 == person2: {person1 == person2}");
            Console.WriteLine($"person1 == person3: {person1 == person3}");
            
            // With expression (non-destructive mutation)
            Console.WriteLine($"Original: {person1}");
            Console.WriteLine($"Modified: {person3}");
            
            // ToString() is auto-generated
            Console.WriteLine(person1);
            
            // Deconstruction
            var (name, age) = person1;
            Console.WriteLine($"Deconstructed: {name}, {age}");
            
            // Record inheritance
            Employee emp = new Employee("Bob", 25, "IT") { Salary = 50000 };
            Console.WriteLine($"Employee: {emp}");
            Console.WriteLine(emp.GetInfo());
            
            // Record struct
            Point p1 = new Point(1, 2);
            Point p2 = p1 with { X = 5 };
            Console.WriteLine($"Point: {p2}");
            
            // Init-only properties
            Product product = new Product("Laptop", 999.99m);
            // product.Price = 899.99m; // Error - init only
            Product updated = product with { Price = 899.99m };
        }
    }
}