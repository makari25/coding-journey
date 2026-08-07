package main

import (
    "fmt"
    "strings"
)

func main() {
    // ============================================
    // BASIC FUNCTION
    // ============================================
    // Syntax: func name(params) returnType { body }
    // Unlike C/Java: Return type comes AFTER parameters
    // Unlike Python: No "def" keyword, types are required
    
    result := add(5, 3)
    fmt.Println("5 + 3 =", result)
    
    // ============================================
    // MULTIPLE RETURN VALUES (Go's Superpower!)
    // ============================================
    // Go can return multiple values natively
    // Python does this with tuples
    // Java/C need to use arrays/objects/structs
    // This makes error handling very clean
    
    quotient, remainder := divide(10, 3)
    fmt.Printf("10 / 3 = %d remainder %d\n", quotient, remainder)
    
    // If you don't need one return value, use _
    quotientOnly, _ := divide(10, 3)
    fmt.Println("Quotient only:", quotientOnly)
    
    // ============================================
    // NAMED RETURN VALUES
    // ============================================
    // Returns can be named - acts like documentation
    // "naked return" returns the named values
    // Use sparingly - can reduce readability in long functions
    
    fmt.Println("\n=== Named returns ===")
    sum := namedAdd(5, 3)
    fmt.Println("Named return:", sum)
    
    // ============================================
    // MULTIPLE RETURN VALUES FOR ERROR HANDLING
    // ============================================
    // This is THE Go pattern for error handling
    // No try-catch, errors are values returned from functions
    
    fmt.Println("\n=== Error handling pattern ===")
    
    // Success case
    result, err := safeDivide(10, 2)
    if err != nil {
        fmt.Println("Error:", err)
    } else {
        fmt.Println("10 / 2 =", result)
    }
    
    // Error case
    result, err = safeDivide(10, 0)
    if err != nil {
        fmt.Println("Error:", err)  // This prints
    } else {
        fmt.Println("Result:", result)
    }
    
    // ============================================
    // VARIADIC FUNCTIONS (Variable arguments)
    // ============================================
    // Like Python's *args, Java's varargs (...)
    // Go uses ... before the type
    
    fmt.Println("\n=== Variadic functions ===")
    total := sum(1, 2, 3, 4, 5)
    fmt.Println("Sum:", total)  // 15
    
    total = sum(10, 20)
    fmt.Println("Sum:", total)  // 30
    
    // Pass a slice to variadic function with ...
    numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
    total = sum(numbers...)
    fmt.Println("Sum of 1-10:", total)  // 55
    
    // ============================================
    // ANONYMOUS FUNCTIONS (Lambdas)
    // ============================================
    // Functions without names, can be assigned to variables
    // Like JavaScript's arrow functions or Python's lambdas
    // But more powerful - can be full multi-statement functions
    
    fmt.Println("\n=== Anonymous functions ===")
    
    // Assigned to variable
    square := func(x int) int {
        return x * x
    }
    fmt.Println("Square of 5:", square(5))
    
    // Immediately invoked
    result = func(a, b int) int {
        return a + b
    }(3, 4)
    fmt.Println("IIFE result:", result)
    
    // ============================================
    // CLOSURES
    // ============================================
    // Functions that capture variables from outer scope
    // Same concept as JavaScript closures
    // The captured variables live as long as the closure exists
    
    fmt.Println("\n=== Closures ===")
    
    // counter returns a closure that "closes over" the count variable
    counter := createCounter()
    fmt.Println(counter())  // 1
    fmt.Println(counter())  // 2
    fmt.Println(counter())  // 3
    
    // Each call to createCounter creates NEW closure with its own count
    counter2 := createCounter()
    fmt.Println(counter2()) // 1 (independent from first counter)
    
    // ============================================
    // FUNCTIONS AS ARGUMENTS (Higher-order functions)
    // ============================================
    // Functions are first-class citizens in Go
    // Like JavaScript, Python, but unlike C (need function pointers)
    
    fmt.Println("\n=== Higher-order functions ===")
    nums := []int{1, 2, 3, 4, 5}
    
    // Pass function as argument
    doubled := transform(nums, func(x int) int {
        return x * 2
    })
    fmt.Println("Doubled:", doubled)
    
    tripled := transform(nums, func(x int) int {
        return x * 3
    })
    fmt.Println("Tripled:", tripled)
    
    // ============================================
    // FUNCTION TYPES
    // ============================================
    // Functions have types that can be used in declarations
    
    fmt.Println("\n=== Function types ===")
    
    // Define a function type
    type MathFunc func(int, int) int
    
    // Use the type
    var operation MathFunc = add
    fmt.Println("Using function type:", operation(10, 5))
    
    // ============================================
    // DEFERRED FUNCTION CALLS
    // ============================================
    // defer schedules a function to run when the enclosing function returns
    // Like Java's try-with-resources or Python's context managers
    // But more flexible - can defer any function
    
    fmt.Println("\n=== Defer ===")
    deferredExample()
    
    // ============================================
    // METHODS VS FUNCTIONS (preview)
    // ============================================
    // Methods have a receiver - associated with a type
    // Will cover in detail in methods section
    
    greeter := Greeter{Name: "Go"}
    greeter.SayHello()  // This is a method
}

// ============================================
// FUNCTION DEFINITIONS
// ============================================

// Basic function - return type after parameters
// Unlike C: int add(int a, int b) { ... }
// Go: func add(a int, b int) int { ... }
func add(a, b int) int {
    return a + b
}

// Multiple return values - parenthesized list
// Python: def divide(a, b): return a//b, a%b
// Java: Would need int[] or Pair<Integer,Integer>
func divide(a, b int) (int, int) {
    quotient := a / b
    remainder := a % b
    return quotient, remainder
}

// Named return values - variables declared in return signature
func namedAdd(a, b int) (result int) {
    // result is already declared with zero value
    result = a + b
    // "naked return" - returns named values
    // WARNING: Only use in short functions for clarity
    return
}

// Error handling pattern - return (result, error)
// error is a built-in interface type
// nil means no error (like null in other languages)
func safeDivide(a, b int) (int, error) {
    if b == 0 {
        // errors.New creates a simple error value
        // Like throwing exception but returns instead
        return 0, fmt.Errorf("cannot divide by zero")
    }
    return a / b, nil  // nil means no error
}

// Variadic function - ... means "any number of arguments"
// Inside function, numbers is a slice of int
func sum(numbers ...int) int {
    total := 0
    for _, num := range numbers {
        total += num
    }
    return total
}

// Closure factory - returns a function
func createCounter() func() int {
    count := 0  // This variable is "captured" by the closure
    return func() int {
        count++
        return count
    }
}

// Higher-order function - takes a function as parameter
// func(int) int is the type: "function that takes int and returns int"
func transform(slice []int, fn func(int) int) []int {
    result := make([]int, len(slice))
    for i, v := range slice {
        result[i] = fn(v)
    }
    return result
}

// Defer example - shows execution order
func deferredExample() {
    // Defers execute in LIFO (Last In, First Out) order
    // Like a stack - last deferred runs first
    defer fmt.Println("1 - First deferred, last to run")
    defer fmt.Println("2 - Second deferred, second to run")
    defer fmt.Println("3 - Third deferred, first to run")
    
    fmt.Println("Main function body executes first")
    
    // Common use case: ensure cleanup happens
    // Even if function panics or returns early
    defer func() {
        fmt.Println("Cleanup happens regardless of how function exits")
    }()
}

// Struct for method demonstration
type Greeter struct {
    Name string
}

// Method - function with receiver
// (g Greeter) is the receiver - like "this" in Java
func (g Greeter) SayHello() {
    fmt.Println("Hello from", g.Name)
}

// _ is used to import a package without using it directly
// This avoids "imported and not used" compilation error
var _ = strings.Join  // Just to show how to handle unused imports