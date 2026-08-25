// 08_Arrays.cs
using System;

namespace ArraysApp
{
    class Program
    {
        static void Main(string[] args)
        {
            // Single-dimensional array
            int[] numbers = new int[5];
            numbers[0] = 10;
            numbers[1] = 20;
            numbers[2] = 30;
            numbers[3] = 40;
            numbers[4] = 50;
            
            // Array initialization
            string[] names = { "Alice", "Bob", "Charlie" };
            
            // Accessing elements
            Console.WriteLine($"First name: {names[0]}");
            Console.WriteLine($"Array length: {names.Length}");
            
            // Iterating array
            foreach (int num in numbers)
            {
                Console.WriteLine($"Number: {num}");
            }
            
            // Multi-dimensional array (2D)
            int[,] matrix = new int[3, 3];
            matrix[0, 0] = 1;
            matrix[1, 1] = 5;
            matrix[2, 2] = 9;
            
            Console.WriteLine("Matrix element [1,1]: " + matrix[1, 1]);
            
            // Jagged array (array of arrays)
            int[][] jagged = new int[3][];
            jagged[0] = new int[] { 1, 2 };
            jagged[1] = new int[] { 3, 4, 5 };
            jagged[2] = new int[] { 6 };
            
            Console.WriteLine("Jagged array [1][2]: " + jagged[1][2]);
            
            // Array methods
            Array.Sort(names);
            int index = Array.IndexOf(numbers, 30);
            Array.Reverse(numbers);
        }
    }
}