// 07_Loops.cs
using System;

namespace LoopsApp
{
    class Program
    {
        static void Main(string[] args)
        {
            // For loop
            Console.WriteLine("For Loop:");
            for (int i = 1; i <= 5; i++)
            {
                Console.WriteLine($"  Count: {i}");
            }
            
            // While loop
            Console.WriteLine("While Loop:");
            int count = 1;
            while (count <= 5)
            {
                Console.WriteLine($"  Count: {count}");
                count++;
            }
            
            // Do-While loop (executes at least once)
            Console.WriteLine("Do-While Loop:");
            int num = 1;
            do
            {
                Console.WriteLine($"  Number: {num}");
                num++;
            } while (num <= 5);
            
            // Foreach loop
            Console.WriteLine("Foreach Loop:");
            string[] fruits = { "Apple", "Banana", "Cherry" };
            foreach (string fruit in fruits)
            {
                Console.WriteLine($"  Fruit: {fruit}");
            }
            
            // Break and Continue
            Console.WriteLine("Break Example:");
            for (int i = 0; i < 10; i++)
            {
                if (i == 5) break;
                Console.WriteLine($"  {i}");
            }
            
            Console.WriteLine("Continue Example:");
            for (int i = 0; i < 5; i++)
            {
                if (i == 2) continue;
                Console.WriteLine($"  {i}");
            }
        }
    }
}