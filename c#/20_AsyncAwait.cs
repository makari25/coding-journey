// 20_AsyncAwait.cs
using System;
using System.Threading;
using System.Threading.Tasks;

namespace AsyncAwaitApp
{
    class Program
    {
        static void Main(string[] args)
        {
            Console.WriteLine("Main start.");
            
            // Call async method (fire and forget)
            DoWorkAsync();
            
            // Call and wait
            Task<string> task = GetDataAsync();
            string result = task.Result;
            Console.WriteLine($"Result: {result}");
            
            // Multiple tasks
            Task task1 = DoWorkAsync("Task 1");
            Task task2 = DoWorkAsync("Task 2");
            Task task3 = DoWorkAsync("Task 3");
            
            Task.WaitAll(task1, task2, task3);
            
            // WhenAll with results
            Task<string> data1 = GetDataAsync("Data 1");
            Task<string> data2 = GetDataAsync("Data 2");
            
            string[] results = await Task.WhenAll(data1, data2);
            foreach (string r in results)
            {
                Console.WriteLine(r);
            }
            
            // WhenAny - completes when first task finishes
            Task firstCompleted = await Task.WhenAny(task1, task2);
            Console.WriteLine("A task completed.");
            
            // Delay
            Console.WriteLine("Waiting 2 seconds...");
            Task delay = Task.Delay(2000);
            delay.Wait();
            Console.WriteLine("Done waiting.");
            
            Console.WriteLine("Main end.");
        }
        
        // Basic async method
        static async Task DoWorkAsync()
        {
            Console.WriteLine("Work started.");
            await Task.Delay(1000);
            Console.WriteLine("Work completed.");
        }
        
        // Async method with parameter
        static async Task DoWorkAsync(string name)
        {
            Console.WriteLine($"{name} started.");
            await Task.Delay(500);
            Console.WriteLine($"{name} completed.");
        }
        
        // Async method returning value
        static async Task<string> GetDataAsync()
        {
            await Task.Delay(1000);
            return "Data fetched";
        }
        
        // Async method with parameter
        static async Task<string> GetDataAsync(string source)
        {
            await Task.Delay(500);
            return $"{source} fetched";
        }
        
        // Cancel async operation
        static async Task LongOperationAsync(CancellationToken token)
        {
            for (int i = 0; i < 10; i++)
            {
                token.ThrowIfCancellationRequested();
                Console.WriteLine($"Step {i}");
                await Task.Delay(500, token);
            }
        }
    }
}