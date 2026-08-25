// 18_Generics.cs
using System;
using System.Collections.Generic;

namespace GenericsApp
{
    // Generic class
    class Box<T>
    {
        private T _value;
        
        public T Value
        {
            get { return _value; }
            set { _value = value; }
        }
        
        public Box(T value)
        {
            _value = value;
        }
        
        public override string ToString()
        {
            return $"Box contains: {_value}";
        }
    }
    
    // Generic class with multiple type parameters
    class Pair<T1, T2>
    {
        public T1 First { get; set; }
        public T2 Second { get; set; }
        
        public Pair(T1 first, T2 second)
        {
            First = first;
            Second = second;
        }
    }
    
    // Generic method
    class Utility
    {
        public T GetDefault<T>()
        {
            return default(T);
        }
        
        public void Swap<T>(ref T a, ref T b)
        {
            T temp = a;
            a = b;
            b = temp;
        }
        
        public T Max<T>(T a, T b) where T : IComparable<T>
        {
            return a.CompareTo(b) > 0 ? a : b;
        }
    }
    
    // Generic with constraint
    class Repository<T> where T : class
    {
        private List<T> _items = new List<T>();
        
        public void Add(T item)
        {
            _items.Add(item);
        }
        
        public T Find(Predicate<T> predicate)
        {
            return _items.Find(predicate);
        }
        
        public List<T> GetAll()
        {
            return new List<T>(_items);
        }
    }
    
    // Constraint types
    class GenericConstraints
    {
        // where T : struct - Value type
        public void ProcessStruct<T>(T value) where T : struct { }
        
        // where T : class - Reference type
        public void ProcessClass<T>(T value) where T : class { }
        
        // where T : new() - Has parameterless constructor
        public T CreateInstance<T>() where T : new()
        {
            return new T();
        }
        
        // where T : BaseClass - Inheritance constraint
        public void ProcessDerived<T>(T value) where T : Animal { }
        
        // where T : IInterface - Interface constraint
        public void ProcessInterface<T>(T value) where T : IComparable { }
    }
    
    class Animal { }
    
    class Program
    {
        static void Main(string[] args)
        {
            // Generic class usage
            Box<int> intBox = new Box<int>(42);
            Box<string> strBox = new Box<string>("Hello");
            
            Console.WriteLine(intBox);
            Console.WriteLine(strBox);
            
            // Multiple type parameters
            Pair<string, int> pair = new Pair<string, int>("Age", 25);
            Console.WriteLine($"{pair.First}: {pair.Second}");
            
            // Generic methods
            Utility util = new Utility();
            int a = 10, b = 20;
            util.Swap(ref a, ref b);
            Console.WriteLine($"After swap: a={a}, b={b}");
            
            int max = util.Max(100, 200);
            Console.WriteLine($"Max: {max}");
            
            // Generic repository
            Repository<string> repo = new Repository<string>();
            repo.Add("Apple");
            repo.Add("Banana");
            
            string found = repo.Find(item => item == "Apple");
        }
    }
}