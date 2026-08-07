package main

// Import statement - unlike Python's "import *" or Java's wildcard imports,
// Go imports specific packages. No semicolons needed (unlike Java/C++)
import "fmt"

// main() is the entry point - similar to Java's public static void main()
// but simpler. No class wrapping needed (unlike Java).
// Must be in package "main" to be executable.
func main() {
    // fmt.Println - similar to Python's print() or Java's System.out.println()
    // But Go's version is a function call, not a method on an object
    fmt.Println("Hello, World!")
    
    // Print with formatting - similar to C's printf but safer (type-checked)
    // %s = string, %d = integer, %f = float, %v = default format
    fmt.Printf("Welcome to %s programming!\n", "Go")
    
    // Raw string literal using backticks - similar to Python's triple quotes
    // Useful for multi-line strings, no escape sequences needed
    multiLine := `This is a
multi-line string
without escape sequences`
    fmt.Println(multiLine)
}