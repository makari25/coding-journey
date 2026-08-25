// 22_Enums.cs
using System;

namespace EnumsApp
{
    // Basic enum
    enum Season
    {
        Spring,
        Summer,
        Autumn,
        Winter
    }
    
    // Enum with explicit values
    enum HttpStatusCode
    {
        OK = 200,
        NotFound = 404,
        ServerError = 500,
        NotImplemented = 501
    }
    
    // Flags enum (bitwise operations)
    [Flags]
    enum Permissions
    {
        None = 0,
        Read = 1,
        Write = 2,
        Execute = 4,
        All = Read | Write | Execute
    }
    
    class Program
    {
        static void Main(string[] args)
        {
            // Using enum
            Season current = Season.Summer;
            Console.WriteLine($"Current season: {current}");
            Console.WriteLine($"Season value: {(int)current}");
            
            // Parse string to enum
            Season parsed = (Season)Enum.Parse(typeof(Season), "Winter");
            Console.WriteLine($"Parsed: {parsed}");
            
            // TryParse
            if (Enum.TryParse("Spring", out Season result))
            {
                Console.WriteLine($"TryParse success: {result}");
            }
            
            // Enum with values
            HttpStatusCode status = HttpStatusCode.OK;
            Console.WriteLine($"Status: {status} = {(int)status}");
            
            // Check enum value
            if (status == HttpStatusCode.OK)
            {
                Console.WriteLine("Request successful");
            }
            
            // Get all values
            var seasons = Enum.GetValues(typeof(Season));
            foreach (Season s in seasons)
            {
                Console.WriteLine($"Season: {s}");
            }
            
            // Get all names
            var names = Enum.GetNames(typeof(Season));
            
            // Flags enum
            Permissions userPerms = Permissions.Read | Permissions.Write;
            Console.WriteLine($"Permissions: {userPerms}");
            
            // Check flag
            bool canRead = (userPerms & Permissions.Read) == Permissions.Read;
            bool canExecute = (userPerms & Permissions.Execute) == Permissions.Execute;
            Console.WriteLine($"Can read: {canRead}");
            Console.WriteLine($"Can execute: {canExecute}");
            
            // Add flag
            userPerms |= Permissions.Execute;
            Console.WriteLine($"After adding Execute: {userPerms}");
            
            // Remove flag
            userPerms &= ~Permissions.Write;
            Console.WriteLine($"After removing Write: {userPerms}");
            
            // Check if all flags set
            bool hasAll = (userPerms & Permissions.All) == Permissions.All;
            Console.WriteLine($"Has all permissions: {hasAll}");
        }
    }
}