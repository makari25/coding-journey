// 14_Collections.cs
using System;
using System.Collections.Generic;

namespace CollectionsApp
{
    class Program
    {
        static void Main(string[] args)
        {
            // List<T> - Dynamic array
            List<int> numbers = new List<int>();
            numbers.Add(10);
            numbers.Add(20);
            numbers.Add(30);
            numbers.Insert(1, 15);
            numbers.Remove(20);
            
            Console.WriteLine($"List count: {numbers.Count}");
            Console.WriteLine($"Contains 30: {numbers.Contains(30)}");
            Console.WriteLine($"Index of 30: {numbers.IndexOf(30)}");
            
            // List initialization
            List<string> names = new List<string> { "Alice", "Bob", "Charlie" };
            
            // Iterate list
            foreach (string name in names)
            {
                Console.WriteLine($"Name: {name}");
            }
            
            // Dictionary<TKey, TValue> - Key-value pairs
            Dictionary<string, int> ages = new Dictionary<string, int>();
            ages.Add("Alice", 30);
            ages["Bob"] = 25;
            ages["Charlie"] = 35;
            
            Console.WriteLine($"Alice's age: {ages["Alice"]}");
            Console.WriteLine($"Contains Bob: {ages.ContainsKey("Bob")}");
            Console.WriteLine($"Has age 35: {ages.ContainsValue(35)}");
            
            // Dictionary initialization
            var capitals = new Dictionary<string, string>
            {
                ["USA"] = "Washington DC",
                ["UK"] = "London",
                ["France"] = "Paris"
            };
            
            // Iterate dictionary
            foreach (var kvp in capitals)
            {
                Console.WriteLine($"{kvp.Key}: {kvp.Value}");
            }
            
            // Queue<T> - FIFO
            Queue<string> queue = new Queue<string>();
            queue.Enqueue("First");
            queue.Enqueue("Second");
            queue.Enqueue("Third");
            
            string first = queue.Dequeue();
            string peek = queue.Peek();
            
            // Stack<T> - LIFO
            Stack<string> stack = new Stack<string>();
            stack.Push("Bottom");
            stack.Push("Middle");
            stack.Push("Top");
            
            string top = stack.Pop();
            string peekStack = stack.Peek();
            
            // HashSet<T> - Unique elements only
            HashSet<int> uniqueNumbers = new HashSet<int>();
            uniqueNumbers.Add(1);
            uniqueNumbers.Add(2);
            uniqueNumbers.Add(2);
            uniqueNumbers.Add(3);
            
            Console.WriteLine($"HashSet count: {uniqueNumbers.Count}");
            Console.WriteLine($"Is subset: {uniqueNumbers.IsSubsetOf(new HashSet<int> { 1, 2, 3, 4 })}");
        }
    }
}