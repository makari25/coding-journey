// 12_Inheritance.cs
using System;

namespace InheritanceApp
{
    // Base class
    class Animal
    {
        public string Name { get; set; }
        public int Age { get; set; }
        
        public Animal(string name, int age)
        {
            Name = name;
            Age = age;
        }
        
        public virtual void MakeSound()
        {
            Console.WriteLine($"{Name} makes a sound.");
        }
        
        public void Eat()
        {
            Console.WriteLine($"{Name} is eating.");
        }
    }
    
    // Derived class
    class Dog : Animal
    {
        public string Breed { get; set; }
        
        // Call base constructor
        public Dog(string name, int age, string breed) : base(name, age)
        {
            Breed = breed;
        }
        
        // Override base method
        public override void MakeSound()
        {
            Console.WriteLine($"{Name} barks: Woof!");
        }
        
        // New method specific to Dog
        public void Fetch()
        {
            Console.WriteLine($"{Name} fetches the ball.");
        }
    }
    
    // Another derived class
    class Cat : Animal
    {
        public bool IsIndoor { get; set; }
        
        public Cat(string name, int age, bool isIndoor) : base(name, age)
        {
            IsIndoor = isIndoor;
        }
        
        public override void MakeSound()
        {
            Console.WriteLine($"{Name} meows: Meow!");
        }
    }
    
    // Abstract class
    abstract class Shape
    {
        public string Color { get; set; }
        
        // Abstract method (must be implemented)
        public abstract double GetArea();
        
        // Virtual method (can be overridden)
        public virtual void Draw()
        {
            Console.WriteLine($"Drawing a {Color} shape.");
        }
    }
    
    class Circle : Shape
    {
        public double Radius { get; set; }
        
        public Circle(double radius, string color)
        {
            Radius = radius;
            Color = color;
        }
        
        public override double GetArea()
        {
            return Math.PI * Radius * Radius;
        }
        
        public override void Draw()
        {
            Console.WriteLine($"Drawing a {Color} circle with radius {Radius}.");
        }
    }
    
    class Program
    {
        static void Main(string[] args)
        {
            // Create derived class objects
            Dog dog = new Dog("Buddy", 3, "Golden Retriever");
            Cat cat = new Cat("Whiskers", 2, true);
            
            // Access base class members
            dog.Eat();
            cat.Eat();
            
            // Polymorphism - overridden methods
            dog.MakeSound();
            cat.MakeSound();
            
            // Derived class specific methods
            dog.Fetch();
            
            // Base class reference pointing to derived object
            Animal animal = new Dog("Rex", 5, "German Shepherd");
            animal.MakeSound(); // Calls Dog's override
            
            // Abstract class usage
            Circle circle = new Circle(5, "Red");
            Console.WriteLine($"Circle area: {circle.GetArea()}");
            circle.Draw();
        }
    }
}