// 19_DelegatesEvents.cs
using System;

namespace DelegatesEventsApp
{
    // Delegate declaration
    delegate double MathOperation(double a, double b);
    
    // Built-in delegates
    // Func<T> - Returns value
    // Action<T> - No return
    // Predicate<T> - Returns bool
    
    class Calculator
    {
        public double Add(double a, double b) => a + b;
        public double Subtract(double a, double b) => a - b;
        public double Multiply(double a, double b) => a * b;
        public double Divide(double a, double b) => b != 0 ? a / b : 0;
    }
    
    // Publisher class
    class Button
    {
        // Event declaration using EventHandler
        public event EventHandler Click;
        
        public string Text { get; set; }
        
        public void Press()
        {
            Console.WriteLine($"Button '{Text}' pressed.");
            OnClick();
        }
        
        // Protected method to raise event
        protected virtual void OnClick()
        {
            Click?.Invoke(this, EventArgs.Empty);
        }
    }
    
    // Custom event args
    class TemperatureEventArgs : EventArgs
    {
        public double OldTemperature { get; }
        public double NewTemperature { get; }
        
        public TemperatureEventArgs(double oldTemp, double newTemp)
        {
            OldTemperature = oldTemp;
            NewTemperature = newTemp;
        }
    }
    
    class Thermostat
    {
        public event EventHandler<TemperatureEventArgs> TemperatureChanged;
        
        private double _temperature;
        public double Temperature
        {
            get { return _temperature; }
            set
            {
                if (_temperature != value)
                {
                    TemperatureEventArgs args = new TemperatureEventArgs(_temperature, value);
                    _temperature = value;
                    TemperatureChanged?.Invoke(this, args);
                }
            }
        }
    }
    
    class Program
    {
        static void Main(string[] args)
        {
            // Custom delegate
            Calculator calc = new Calculator();
            MathOperation op = calc.Add;
            Console.WriteLine($"Delegate: {op(5, 3)}");
            
            // Multicast delegate
            MathOperation multiOp = calc.Add;
            multiOp += calc.Subtract;
            multiOp += calc.Multiply;
            
            Delegate[] delegates = multiOp.GetInvocationList();
            foreach (Delegate d in delegates)
            {
                MathOperation singleOp = (MathOperation)d;
                Console.WriteLine($"Result: {singleOp(10, 5)}");
            }
            
            // Func delegate (returns value)
            Func<int, int, int> add = (a, b) => a + b;
            Console.WriteLine($"Func: {add(3, 4)}");
            
            // Action delegate (no return)
            Action<string> print = msg => Console.WriteLine($"Action: {msg}");
            print("Hello from Action");
            
            // Predicate delegate (returns bool)
            Predicate<int> isPositive = x => x > 0;
            Console.WriteLine($"Predicate: {isPositive(5)}");
            
            // Anonymous method
            MathOperation anon = delegate(double a, double b)
            {
                return a + b;
            };
            
            // Lambda expression
            MathOperation lambda = (a, b) => a * b;
            Console.WriteLine($"Lambda: {lambda(4, 5)}");
            
            // Events
            Button button = new Button { Text = "Submit" };
            button.Click += Button_Click;
            button.Click += (sender, e) => Console.WriteLine("Lambda handler called");
            button.Press();
            
            // Custom event args
            Thermostat thermostat = new Thermostat();
            thermostat.TemperatureChanged += Thermostat_TemperatureChanged;
            thermostat.Temperature = 25;
            thermostat.Temperature = 30;
        }
        
        static void Button_Click(object sender, EventArgs e)
        {
            Console.WriteLine("Button clicked event handled!");
        }
        
        static void Thermostat_TemperatureChanged(object sender, TemperatureEventArgs e)
        {
            Console.WriteLine($"Temp changed from {e.OldTemperature}°C to {e.NewTemperature}°C");
        }
    }
}