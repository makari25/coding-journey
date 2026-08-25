// 09_Strings.cs
using System;

namespace StringsApp
{
    class Program
    {
        static void Main(string[] args)
        {
            string firstName = "John";
            string lastName = "Doe";
            
            // Concatenation
            string fullName = firstName + " " + lastName;
            Console.WriteLine($"Full name: {fullName}");
            
            // String interpolation
            string greeting = $"Hello, {firstName} {lastName}!";
            
            // String properties
            Console.WriteLine($"Length: {fullName.Length}");
            Console.WriteLine($"Upper: {fullName.ToUpper()}");
            Console.WriteLine($"Lower: {fullName.ToLower()}");
            
            // String methods
            string text = "  Hello World  ";
            Console.WriteLine($"Trimmed: '{text.Trim()}'");
            Console.WriteLine($"Contains 'John': {fullName.Contains("John")}");
            Console.WriteLine($"Starts with 'John': {fullName.StartsWith("John")}");
            Console.WriteLine($"Ends with 'Doe': {fullName.EndsWith("Doe")}");
            Console.WriteLine($"Replace: {fullName.Replace("John", "Jane")}");
            Console.WriteLine($"Substring: {fullName.Substring(0, 4)}");
            Console.WriteLine($"Index of 'Doe': {fullName.IndexOf("Doe")}");
            Console.WriteLine($"Split:");
            string[] words = fullName.Split(' ');
            foreach (string word in words)
            {
                Console.WriteLine($"  {word}");
            }
            
            // String comparison
            string a = "hello";
            string b = "HELLO";
            Console.WriteLine($"Equal (case-sensitive): {a == b}");
            Console.WriteLine($"Equal (case-insensitive): {a.Equals(b, StringComparison.OrdinalIgnoreCase)}");
            
            // Verbatim string (ignores escape sequences)
            string path = @"C:\Users\John\Documents";
            string multiLine = @"Line 1
Line 2
Line 3";
            
            // Raw string literal (C# 11+)
            string rawString = """This is a "raw" string literal""";
        }
    }
}