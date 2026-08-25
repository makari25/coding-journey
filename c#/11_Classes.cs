using System;
namespace ClassesApp
{
    class Person
    {
        private string _name;
        private int _age;

        public string Name
        {
            get { return _name;}
            set { _name = value;}
        }
        public int Age { get; set;}

        public string Country { get; private set; } = "USA";

        public Person(string name, int age)
        {
            _name = name;
            Age = 0;
        }

        public void Introduce()
        {
            Console.WriteLine("$Hi, I'm {_name} and I'm {Age} years fucking old twat!!");

        }

        public int GetBirthYear()
        {
            return DateTime.Now.Year - Age;
        }
    }

     class Calculator
    {
        public static double Pi = 3.14159;
        
        public static int Add(int a, int b)
        {
            return a + b;
        }
    }
// 11_Classes.cs
using System;

namespace ClassesApp
{
    // Class definition
    class Person
    {
        // Fields (private by convention)
        private string _name;
        private int _age;
        
        // Properties (with backing field)
        public string Name
        {
            get { return _name; }
            set { _name = value; }
        }
        
        // Auto-implemented property
        public int Age { get; set; }
        
        // Read-only property
        public string Country { get; private set; } = "USA";
        
        // Constructor
        public Person(string name, int age)
        {
            _name = name;
            Age = age;
        }
        
        // Parameterless constructor
        public Person()
        {
            _name = "Unknown";
            Age = 0;
        }
        
        // Method
        public void Introduce()
        {
            Console.WriteLine($"Hi, I'm {_name} and I'm {Age} years old.");
        }
        
        // Method with return value
        public int GetBirthYear()
        {
            return DateTime.Now.Year - Age;
        }
    }
    
    // Class with static members
    class Calculator
    {
        public static double Pi = 3.14159;
        
        public static int Add(int a, int b)
        {
            return a + b;
        }
    }
    
    class Program
    {
        static void Main(string[] args)
        {
            // Create objects using constructor
            Person person1 = new Person("Alice", 30);
            Person person2 = new Person();
            
            // Access properties
            person2.Name = "Bob";
            person2.Age = 25;
            
            // Call methods
            person1.Introduce();
            person2.Introduce();
            
            Console.WriteLine($"Alice's birth year: {person1.GetBirthYear()}");
            
            // Static members (no object needed)
            Console.WriteLine($"Pi: {Calculator.Pi}");
            Console.WriteLine($"Add: {Calculator.Add(10, 20)}");
        }
    } 


}