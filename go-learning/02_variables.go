package main

import "fmt"

func main() {
    // ============================================
    // VAR KEYWORD - Explicit declaration
    // ============================================
    // Similar to: Java's "int x = 10;" or C's "int x = 10;"
    // But Go allows type inference: "var x = 10" (type inferred)
    
    // With type - explicit, used when type isn't obvious
    var name string = "John"
    var age int = 25
    var height float64 = 5.9
    var isStudent bool = true
    
    fmt.Println("=== var with type ===")
    fmt.Println(name, age, height, isStudent)
    
    // Without type - type inferred from value
    // Similar to: C++'s "auto x = 10;" or JavaScript's "let x = 10;"
    // But Go is still statically typed - can't change type later
    var city = "New York"  // type inferred as string
    var count = 100        // type inferred as int
    
    fmt.Println("=== var without type (inferred) ===")
    fmt.Println(city, count)
    
    // ============================================
    // SHORT DECLARATION (:=) - Most Common
    // ============================================
    // This is Go's most popular way to declare variables
    // Similar to: Python's "x = 10" but with type safety
    // Different from: JavaScript's "let" - can only use inside functions
    
    // NOTE: := can ONLY be used inside functions, not at package level
    // This prevents global variable sprawl (common bug source in other languages)
    
    language := "Go"       // string
    version := 1.22        // float64 (decimal literals are float64 by default)
    popular := true        // bool
    
    fmt.Println("=== Short declaration (:=) ===")
    fmt.Println(language, version, popular)
    
    // ============================================
    // MULTIPLE VARIABLES AT ONCE
    // ============================================
    // Go allows declaring multiple variables in one statement
    // More concise than Java/C where each needs separate declaration
    
    var x, y, z int = 1, 2, 3
    fmt.Println("=== Multiple vars ===")
    fmt.Println(x, y, z)
    
    // Different types in same declaration
    var (
        firstName = "Jane"
        lastName  = "Doe"
        salary    = 75000.50
    )
    fmt.Println("=== Var block ===")
    fmt.Println(firstName, lastName, salary)
    
    // Multiple assignment with :=
    a, b, c := 10, 20, 30
    fmt.Println("=== Multiple := ===")
    fmt.Println(a, b, c)
    
    // Swap variables - Pythonic! No temp variable needed
    // In Java/C: int temp = a; a = b; b = temp;
    // In Go: a, b = b, a (like Python)
    a, b = b, a
    fmt.Println("After swap:", a, b)
    
    // ============================================
    // ZERO VALUES
    // ============================================
    // Go initializes variables to zero values automatically
    // This prevents undefined behavior (unlike C/C++)
    // Similar to: Java's default values for class fields
    
    var defaultInt int      // 0
    var defaultFloat float64 // 0
    var defaultString string // "" (empty string, NOT null)
    var defaultBool bool    // false
    
    fmt.Println("=== Zero values ===")
    fmt.Printf("int: %d, float: %f, string: '%s', bool: %v\n",
        defaultInt, defaultFloat, defaultString, defaultBool)
    
    // ============================================
    // CONSTANTS
    // ============================================
    // Constants are immutable values determined at compile time
    // Similar to: Java's "final", C++'s "const", JavaScript's "const"
    // But Go's constants can be character, string, boolean, or numeric
    
    const Pi = 3.14159
    const AppName = "MyApp"
    const MaxRetries = 3
    
    // Constant block - like enum-like grouping
    const (
        StatusOK       = 200
        StatusNotFound = 404
        StatusError    = 500
    )
    
    // iota - auto-incrementing constant generator
    // Similar to: enum in other languages but more flexible
    // Each line gets the next value (0, 1, 2, ...)
    const (
        Sunday = iota    // 0
        Monday           // 1
        Tuesday          // 2
        Wednesday        // 3
        Thursday         // 4
        Friday           // 5
        Saturday         // 6
    )
    
    fmt.Println("=== Constants ===")
    fmt.Println(Pi, AppName, MaxRetries)
    fmt.Println("HTTP Status:", StatusOK, StatusNotFound, StatusError)
    fmt.Println("Days:", Sunday, Monday, Tuesday)
}