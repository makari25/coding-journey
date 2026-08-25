// 10_Methods.cs
using System;

namespace MethodsApp
{
    class Program
    {
        static void Main(string[] args)
        {
            // Calling void method
            SayHello();
            
            // Calling method with parameters
            Greet("Alice");
            
            // Calling method with return value
            int sum = Add(5, 3);
            Console.WriteLine($"Sum: {sum}");
            
            // Calling method with multiple return values (tuple)
            var (quotient, remainder) = Divide(17, 5);
            Console.WriteLine($"Quotient: {quotient}, Remainder: {remainder}");
            
            // Calling method with default parameters
            PrintMessage("Hello");
            PrintMessage("Hi", 3);
            
            // Calling method with named arguments
            CreateUser(age: 25, name: "Bob");
            
            // Calling method with params
            int total = SumAll(1, 2, 3, 4, 5);
            Console.WriteLine($"Total: {total}");
            
            // Method overloading
            Console.WriteLine($"Add int: {Add(5, 3)}");
            Console.WriteLine($"Add double: {Add(5.5, 3.3)}");
            Console.WriteLine($"Add three: {Add(1, 2, 3)}");
        }
        
        // Simple void method
        static void SayHello()
        {
            Console.WriteLine("Hello!");
        }
        
        // Method with parameter
        static void Greet(string name)
        {
            Console.WriteLine($"Hello, {name}!");
        }
        
        // Method with return value
        static int Add(int a, int b)
        {
            return a + b;
        }
        
        // Method returning tuple
        static (int quotient, int remainder) Divide(int dividend, int divisor)
        {
            int quotient = dividend / divisor;
            int remainder = dividend % divisor;
            return (quotient, remainder);
        }
        
        // Method with default parameter
        static void PrintMessage(string message, int times = 1)
        {
            for (int i = 0; i < times; i++)
            {
                Console.WriteLine(message);
            }
        }
        
        // Method demonstrating named arguments
        static void CreateUser(string name, int age)
        {
            Console.WriteLine($"User: {name}, Age: {age}");
        }
        
        // Method with params (variable arguments)
        static int SumAll(params int[] numbers)
        {
            int sum = 0;
            foreach (int num in numbers)
            {
                sum += num;
            }
            return sum;
        }
        
        // Method overloading (same name, different parameters)
        static double Add(double a, double b)
        {
            return a + b;
        }
        
        static int Add(int a, int b, int c)
        {
            return a + b + c;
        }
    }
}