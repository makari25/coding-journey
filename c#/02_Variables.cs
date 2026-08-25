// 02_Variables.cs
using System;

namespace VariablesApp
{
    class Program
    {
        static void Main(string[] args)
        {
            // Integer types
            int age = 25;
            long bigNumber = 9000000000L;
            short smallNumber = 32767;
            byte tinyNumber = 255;
            
            // Floating-point types
            float price = 19.99f;
            double pi = 3.14159265358979;
            decimal currency = 1000.50m;
            
            // Character and String
            char grade = 'A';
            string name = "John Doe";
            
            // Boolean
            bool isActive = true;
            bool isDeleted = false;
            
            // Var - compiler infers type
            var city = "New York";
            var count = 100;
            
            // Constants
            const double GRAVITY = 9.81;
            
            Console.WriteLine($"Name: {name}, Age: {age}");
            Console.WriteLine($"Grade: {grade}, Active: {isActive}");
            Console.WriteLine($"Pi: {pi}, Gravity: {GRAVITY}");
        }
    }
}
//how to run
//dotnet new console -n VariablesApp
//cd VariablesApp
//::Replace Program.cs content
//dotnet run