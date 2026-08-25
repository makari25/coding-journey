// 25_PatternMatching.cs
using System;

namespace PatternMatchingApp
{
    class Shape { }
    class Circle : Shape { public double Radius { get; set; } }
    class Rectangle : Shape { public double Width { get; set; } public double Height { get; set; } }
    class Triangle : Shape { public double Base { get; set; } public double Height { get; set; } }
    
    class Program
    {
        static void Main(string[] args)
        {
            // Type pattern
            object obj = "Hello";
            if (obj is string s)
            {
                Console.WriteLine($"String: {s}");
            }
            
            // Switch expression with patterns
            double area = GetArea(new Circle { Radius = 5 });
            Console.WriteLine($"Area: {area}");
            
            // Property pattern
            Person person = new Person { Name = "Alice", Age = 30 };
            string description = person switch
            {
                { Age: < 18 } => "Minor",
                { Age: >= 18, Age: < 65 } => "Adult",
                { Age: >= 65 } => "Senior",
                _ => "Unknown"
            };
            Console.WriteLine($"Description: {description}");
            
            // Logical patterns (C# 9+)
            int number = 15;
            string numType = number switch
            {
                < 0 => "Negative",
                >= 0 and <= 10 => "Small",
                > 10 and < 100 => "Medium",
                >= 100 => "Large"
            };
            Console.WriteLine($"Number type: {numType}");
            
            // Not pattern
            bool isNotZero = number is not 0;
            
            // Or pattern
            bool isSmallOrLarge = number is (< 10 or > 100);
            
            // Parenthesized pattern
            bool inRange = number is (>= 10 and <= 20);
            
            // List patterns (C# 11+)
            int[] numbers = { 1, 2, 3 };
            bool isOneTwoThree = numbers is [1, 2, 3];
            bool startsWithOne = numbers is [1, ..];
            bool endsWithThree = numbers is [.., 3];
            bool hasThreeElements = numbers is [_, _, _];
            
            // Relational pattern in switch
            string grade = GetGrade(85);
            Console.WriteLine($"Grade: {grade}");
        }
        
        static double GetArea(Shape shape)
        {
            return shape switch
            {
                Circle c => Math.PI * c.Radius * c.Radius,
                Rectangle r => r.Width * r.Height,
                Triangle t => 0.5 * t.Base * t.Height,
                null => throw new ArgumentNullException(nameof(shape)),
                _ => throw new ArgumentException("Unknown shape")
            };
        }
        
        static string GetGrade(int score)
        {
            return score switch
            {
                >= 90 => "A",
                >= 80 => "B",
                >= 70 => "C",
                >= 60 => "D",
                _ => "F"
            };
        }
    }
    
    class Person
    {
        public string Name { get; set; }
        public int Age { get; set; }
    }
}