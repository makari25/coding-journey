// 04_TypeConversion.cs
using System;

namespace TypeConversionApp
{
    class Program
    {
        static void Main(string[] args)
        {
            // Implicit conversion (safe, no data loss)
            int num = 100;
            long bigNum = num;
            double decimalNum = num;
            
            // Explicit conversion (cast - possible data loss)
            double pi = 3.99;
            int intPi = (int)pi;
            
            // Parse method (string to number)
            string numberStr = "123";
            int parsedNum = int.Parse(numberStr);
            
            // TryParse (safe parsing)
            string input = "456";
            if (int.TryParse(input, out int result))
            {
                Console.WriteLine($"Parsed successfully: {result}");
            }
            else
            {
                Console.WriteLine("Parsing failed");
            }
            
            // Convert class
            string text = "789";
            int converted = Convert.ToInt32(text);
            double convertedDouble = Convert.ToDouble(text);
            
            // ToString method
            int value = 42;
            string strValue = value.ToString();
            
            Console.WriteLine($"Implicit: {bigNum}, {decimalNum}");
            Console.WriteLine($"Explicit: {intPi}");
            Console.WriteLine($"Converted: {converted}, {convertedDouble}");
            Console.WriteLine($"ToString: {strValue}");
        }
    }
}
//run
//dotnet new console -n TypeConversionApp
//cd TypeConversionApp
//::Replace Program.cs content
//dotnet run