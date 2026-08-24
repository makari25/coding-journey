// 03_UserInput.cs
using System;

namespace UserInputApp
{
    class Program
    {
        static void Main(string[] args)
        {
            Console.Write("Enter your name: ");
            string name = Console.ReadLine();
            
            Console.Write("Enter your age: ");
            int age = int.Parse(Console.ReadLine());
            
            Console.Write("Enter your height (meters): ");
            double height = double.Parse(Console.ReadLine());
            
            Console.Write("Are you a student? (true/false): ");
            bool isStudent = bool.Parse(Console.ReadLine());
            
            Console.WriteLine($"Hello {name}!");
            Console.WriteLine($"You are {age} years old.");
            Console.WriteLine($"Your height is {height}m.");
            Console.WriteLine($"Student status: {isStudent}");
        }
    }
}