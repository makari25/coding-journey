// 24_ExtensionMethods.cs
using System;
using System.Collections.Generic;
using System.Linq;

namespace ExtensionMethodsApp
{
    // Must be in static class
    public static class StringExtensions
    {
        // First parameter with 'this' keyword
        public static string ReverseString(this string str)
        {
            char[] chars = str.ToCharArray();
            Array.Reverse(chars);
            return new string(chars);
        }
        
        public static int WordCount(this string str)
        {
            return str.Split(new[] { ' ', '\t', '\n' }, 
                StringSplitOptions.RemoveEmptyEntries).Length;
        }
        
        public static string ToTitleCase(this string str)
        {
            if (string.IsNullOrEmpty(str))
                return str;
            
            string[] words = str.Split(' ');
            for (int i = 0; i < words.Length; i++)
            {
                if (words[i].Length > 0)
                {
                    words[i] = char.ToUpper(words[i][0]) + 
                               words[i].Substring(1).ToLower();
                }
            }
            return string.Join(" ", words);
        }
    }
    
    public static class IntExtensions
    {
        public static bool IsEven(this int num)
        {
            return num % 2 == 0;
        }
        
        public static bool IsPrime(this int num)
        {
            if (num < 2) return false;
            for (int i = 2; i <= Math.Sqrt(num); i++)
            {
                if (num % i == 0) return false;
            }
            return true;
        }
        
        public static int Factorial(this int num)
        {
            if (num < 0) throw new ArgumentException("Cannot compute factorial of negative");
            if (num == 0) return 1;
            int result = 1;
            for (int i = 1; i <= num; i++)
            {
                result *= i;
            }
            return result;
        }
    }
    
    public static class IEnumerableExtensions
    {
        public static T Second<T>(this IEnumerable<T> source)
        {
            return source.Skip(1).First();
        }
        
        public static IEnumerable<T> Shuffle<T>(this IEnumerable<T> source)
        {
            Random rnd = new Random();
            return source.OrderBy(x => rnd.Next());
        }
    }
    
    class Program
    {
        static void Main(string[] args)
        {
            // String extensions
            string text = "hello world";
            Console.WriteLine($"Reversed: {text.ReverseString()}");
            Console.WriteLine($"Word count: {text.WordCount()}");
            Console.WriteLine($"Title case: {text.ToTitleCase()}");
            
            // Int extensions
            int num = 17;
            Console.WriteLine($"{num} is even: {num.IsEven()}");
            Console.WriteLine($"{num} is prime: {num.IsPrime()}");
            Console.WriteLine($"5! = {5.Factorial()}");
            
            // IEnumerable extensions
            List<string> names = new List<string> { "Alice", "Bob", "Charlie" };
            Console.WriteLine($"Second: {names.Second()}");
            
            List<int> numbers = Enumerable.Range(1, 10).ToList();
            var shuffled = numbers.Shuffle();
            Console.WriteLine($"Shuffled: {string.Join(", ", shuffled)}");
        }
    }
}