// 16_Exceptions.cs
using System;

namespace ExceptionsApp
{
    class CustomException : Exception
    {
        public int ErrorCode { get; }
        
        public CustomException(string message, int errorCode) : base(message)
        {
            ErrorCode = errorCode;
        }
    }
    
    class Program
    {
        static void Main(string[] args)
        {
            // Basic try-catch
            try
            {
                int result = Divide(10, 0);
            }
            catch (DivideByZeroException ex)
            {
                Console.WriteLine($"Cannot divide by zero: {ex.Message}");
            }
            catch (Exception ex)
            {
                Console.WriteLine($"General error: {ex.Message}");
            }
            
            // Try-catch-finally
            try
            {
                ParseNumber("abc");
            }
            catch (FormatException ex)
            {
                Console.WriteLine($"Format error: {ex.Message}");
            }
            finally
            {
                Console.WriteLine("Finally always executes.");
            }
            
            // Multiple catches
            try
            {
                int[] arr = new int[3];
                arr[10] = 5;
            }
            catch (IndexOutOfRangeException ex)
            {
                Console.WriteLine($"Index error: {ex.Message}");
            }
            catch (Exception ex)
            {
                Console.WriteLine($"Error: {ex.Message}");
            }
            
            // Try-catch with variable declaration (C# 7+)
            try
            {
                throw new CustomException("Custom error occurred", 500);
            }
            catch (CustomException ex) when (ex.ErrorCode == 500)
            {
                Console.WriteLine($"Server error: {ex.Message}");
            }
            
            // Using statement (for IDisposable)
            using (System.IO.StreamReader reader = new System.IO.StreamReader("file.txt"))
            {
                // reader automatically disposed
            }
        }
        
        static int Divide(int a, int b)
        {
            if (b == 0)
            {
                throw new DivideByZeroException("Division by zero is not allowed.");
            }
            return a / b;
        }
        
        static int ParseNumber(string input)
        {
            if (!int.TryParse(input, out int result))
            {
                throw new FormatException($"'{input}' is not a valid number.");
            }
            return result;
        }
    }
}