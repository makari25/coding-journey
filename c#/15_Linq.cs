// 15_Linq.cs
using System;
using System.Collections.Generic;
using System.Linq;

namespace LinqApp
{
    class Student
    {
        public string Name { get; set; }
        public int Age { get; set; }
        public double GPA { get; set; }
        public string Major { get; set; }
    }
    
    class Program
    {
        static void Main(string[] args)
        {
            List<Student> students = new List<Student>
            {
                new Student { Name = "Alice", Age = 20, GPA = 3.8, Major = "CS" },
                new Student { Name = "Bob", Age = 22, GPA = 3.2, Major = "Math" },
                new Student { Name = "Charlie", Age = 21, GPA = 3.9, Major = "CS" },
                new Student { Name = "Diana", Age = 23, GPA = 3.5, Major = "Physics" },
                new Student { Name = "Eve", Age = 20, GPA = 3.7, Major = "CS" }
            };
            
            // Where - Filter
            var csStudents = students.Where(s => s.Major == "CS");
            foreach (var s in csStudents)
            {
                Console.WriteLine($"CS Student: {s.Name}");
            }
            
            // OrderBy - Sort
            var byGPA = students.OrderBy(s => s.GPA);
            var byGPADesc = students.OrderByDescending(s => s.GPA);
            
            // Select - Projection
            var names = students.Select(s => s.Name);
            var nameAge = students.Select(s => new { s.Name, s.Age });
            
            // First / FirstOrDefault
            Student first = students.First(s => s.Major == "CS");
            Student firstOr = students.FirstOrDefault(s => s.Major == "Art");
            
            // Single / SingleOrDefault
            Student single = students.Single(s => s.Name == "Alice");
            
            // Any / All
            bool hasCS = students.Any(s => s.Major == "CS");
            bool allOlder = students.All(s => s.Age >= 18);
            
            // Count
            int csCount = students.Count(s => s.Major == "CS");
            
            // Min / Max / Average / Sum
            double maxGPA = students.Max(s => s.GPA);
            double minGPA = students.Min(s => s.GPA);
            double avgGPA = students.Average(s => s.GPA);
            
            // Take / Skip
            var top2 = students.OrderByDescending(s => s.GPA).Take(2);
            var skip1 = students.OrderBy(s => s.Name).Skip(1);
            
            // GroupBy
            var byMajor = students.GroupBy(s => s.Major);
            foreach (var group in byMajor)
            {
                Console.WriteLine($"Major: {group.Key}, Count: {group.Count()}");
            }
            
            // Query syntax (alternative)
            var query = from s in students
                        where s.Major == "CS" && s.GPA > 3.5
                        orderby s.GPA descending
                        select new { s.Name, s.GPA };
            
            foreach (var item in query)
            {
                Console.WriteLine($"Query: {item.Name} - {item.GPA}");
            }
        }
    }
}