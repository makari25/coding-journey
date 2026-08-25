// 05_Operators.cs
using System;

namespace OperatorsApp
{
    class Program
    {
        static void Main(string[] args)
        {
            int a = 10, b = 3;
            
            // Arithmetic operators
            Console.WriteLine($"Addition: {a + b}");
            Console.WriteLine($"Subtraction: {a - b}");
            Console.WriteLine($"Multiplication: {a * b}");
            Console.WriteLine($"Division: {a / b}");
            Console.WriteLine($"Modulus: {a % b}");
            
            // Comparison operators
            Console.WriteLine($"Equal: {a == b}");
            Console.WriteLine($"Not Equal: {a != b}");
            Console.WriteLine($"Greater: {a > b}");
            Console.WriteLine($"Less: {a < b}");
            Console.WriteLine($"Greater or Equal: {a >= b}");
            Console.WriteLine($"Less or Equal: {a <= b}");
            
            // Logical operators
            bool x = true, y = false;
            Console.WriteLine($"AND: {x && y}");
            Console.WriteLine($"OR: {x || y}");
            Console.WriteLine($"NOT: {!x}");
            
            // Assignment operators
            int num = 10;
            num += 5;
            num -= 3;
            num *= 2;
            num /= 4;
            num %= 3;
            Console.WriteLine($"After assignments: {num}");
            
            // Null coalescing operator
            string name = null;
            string displayName = name ?? "Anonymous";
            Console.WriteLine($"Display: {displayName}");
            
            // Ternary operator
            int age = 20;
            string status = age >= 18 ? "Adult" : "Minor";
            Console.WriteLine($"Status: {status}");
        }
    }
}