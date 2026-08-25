// 17_FileIO.cs
using System;
using System.IO;

namespace FileIOApp
{
    class Program
    {
        static void Main(string[] args)
        {
            string filePath = "test.txt";
            string dirPath = "testdir";
            
            // Write text to file (overwrites)
            File.WriteAllText(filePath, "Hello, World!");
            
            // Append text to file
            File.AppendAllText(filePath, "\nSecond line.");
            
            // Write multiple lines
            string[] lines = { "Line 1", "Line 2", "Line 3" };
            File.WriteAllLines("lines.txt", lines);
            
            // Read entire file
            string content = File.ReadAllText(filePath);
            
            // Read all lines
            string[] allLines = File.ReadAllLines("lines.txt");
            foreach (string line in allLines)
            {
                Console.WriteLine(line);
            }
            
            // StreamReader (for large files)
            using (StreamReader reader = new StreamReader(filePath))
            {
                string line;
                while ((line = reader.ReadLine()) != null)
                {
                    Console.WriteLine($"Read: {line}");
                }
            }
            
            // StreamWriter
            using (StreamWriter writer = new StreamWriter("output.txt"))
            {
                writer.WriteLine("Written with StreamWriter");
                writer.WriteLine("Another line");
            }
            
            // Directory operations
            Directory.CreateDirectory(dirPath);
            Console.WriteLine($"Directory exists: {Directory.Exists(dirPath)}");
            
            string[] files = Directory.GetFiles(".");
            string[] dirs = Directory.GetDirectories(".");
            
            // File operations
            Console.WriteLine($"File exists: {File.Exists(filePath)}");
            File.Copy(filePath, "copy.txt", true);
            File.Move("copy.txt", Path.Combine(dirPath, "moved.txt"));
            File.Delete("copy.txt");
            
            // Path utilities
            string fullPath = Path.GetFullPath("test.txt");
            string fileName = Path.GetFileName(fullPath);
            string ext = Path.GetExtension(fullPath);
            string dir = Path.GetDirectoryName(fullPath);
            
            // Cleanup
            File.Delete(filePath);
            File.Delete("lines.txt");
            File.Delete("output.txt");
            File.Delete(Path.Combine(dirPath, "moved.txt"));
            Directory.Delete(dirPath);
        }
    }
}