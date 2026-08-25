// 13_Interfaces.cs
using System;

namespace InterfacesApp
{
    // Interface definition
    interface IMovable
    {
        void Move();
        double Speed { get; set; }
    }
    
    interface IDrawable
    {
        void Draw();
    }
    
    interface IResizable
    {
        void Resize(double factor);
    }
    
    // Class implementing single interface
    class Car : IMovable
    {
        public string Brand { get; set; }
        public double Speed { get; set; }
        
        public Car(string brand)
        {
            Brand = brand;
            Speed = 0;
        }
        
        public void Move()
        {
            Console.WriteLine($"{Brand} is moving at {Speed} km/h.");
        }
        
        public void Accelerate(double amount)
        {
            Speed += amount;
        }
    }
    
    // Class implementing multiple interfaces
    class Rectangle : IMovable, IDrawable, IResizable
    {
        public double Width { get; set; }
        public double Height { get; set; }
        public double Speed { get; set; }
        
        public Rectangle(double width, double height)
        {
            Width = width;
            Height = height;
        }
        
        public void Move()
        {
            Console.WriteLine($"Rectangle moving at {Speed} px/s.");
        }
        
        public void Draw()
        {
            Console.WriteLine($"Drawing rectangle {Width}x{Height}.");
        }
        
        public void Resize(double factor)
        {
            Width *= factor;
            Height *= factor;
            Console.WriteLine($"Resized to {Width}x{Height}.");
        }
    }
    
    // Default interface methods (C# 8.0+)
    interface ILogger
    {
        void Log(string message);
        
        void LogError(string message)
        {
            Log($"ERROR: {message}");
        }
    }
    
    class ConsoleLogger : ILogger
    {
        public void Log(string message)
        {
            Console.WriteLine(message);
        }
    }
    
    class Program
    {
        static void Main(string[] args)
        {
            // Interface as type
            IMovable car = new Car("Toyota");
            car.Speed = 100;
            car.Move();
            
            // Multiple interfaces
            Rectangle rect = new Rectangle(10, 5);
            rect.Speed = 50;
            rect.Move();
            rect.Draw();
            rect.Resize(2);
            
            // Interface collection
            IMovable[] movables = { new Car("Honda"), new Rectangle(5, 5) };
            foreach (IMovable m in movables)
            {
                m.Speed = 60;
                m.Move();
            }
            
            // Default interface method
            ILogger logger = new ConsoleLogger();
            logger.Log("Info message");
            logger.LogError("Something went wrong");
        }
    }
}