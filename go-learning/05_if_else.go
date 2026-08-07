package main

import "fmt"

func main() {
    // ============================================
    // BASIC IF STATEMENT
    // ============================================
    // NOTE: No parentheses around condition (unlike C/Java)
    // This is mandatory in Go - enforced style
    
    age := 18
    
    // Go style (required)
    if age >= 18 {
        fmt.Println("Adult")
    }
    
    // This would be SYNTAX ERROR:
    // if (age >= 18) {  // ERROR: unnecessary parentheses
    //     fmt.Println("Adult")
    // }
    
    // ============================================
    // IF-ELSE
    // ============================================
    temperature := 25
    
    if temperature > 30 {
        fmt.Println("Hot")
    } else if temperature > 20 {
        fmt.Println("Warm")  // This prints
    } else {
        fmt.Println("Cold")
    }
    
    // ============================================
    // IF WITH INITIALIZATION STATEMENT (Go Idiom!)
    // ============================================
    // This is a unique and popular Go feature
    // Variable declared in if statement is scoped to if-else block
    // Useful for error handling pattern
    
    // Traditional way (works but variable scope is larger)
    fileSize := getFileSize()
    if fileSize > 1000 {
        fmt.Println("Large file:", fileSize)
    }
    // fileSize still accessible here (might not want this)
    
    // Go way - variable scoped to if block
    if size := getFileSize(); size > 1000 {
        fmt.Println("Large file (Go way):", size)
    } else {
        fmt.Println("Small file:", size)
    }
    // size NOT accessible here - prevents variable pollution
    
    // This pattern is extremely common for error handling:
    // if err := doSomething(); err != nil {
    //     return err
    // }
    
    // ============================================
    // COMPARING WITH OTHER LANGUAGES
    // ============================================
    
    // Python style (indentation-based):
    // if age >= 18:
    //     print("Adult")
    
    // Java style (parentheses required):
    // if (age >= 18) {
    //     System.out.println("Adult");
    // }
    
    // Go style (no parentheses, braces required):
    if age >= 18 {
        fmt.Println("Adult")
    }
    
    // ============================================
    // COMMON PATTERNS
    // ============================================
    
    // Multiple conditions
    score := 85
    if score >= 90 {
        fmt.Println("Grade: A")
    } else if score >= 80 {
        fmt.Println("Grade: B")  // This prints
    } else if score >= 70 {
        fmt.Println("Grade: C")
    } else {
        fmt.Println("Grade: F")
    }
    
    // Logical operators in conditions
    username := "admin"
    password := "secret123"
    
    if username == "admin" && password == "secret123" {
        fmt.Println("Access granted")
    } else if username != "" || password != "" {
        fmt.Println("Invalid credentials")
    } else {
        fmt.Println("Please enter credentials")
    }
    
    // Negation
    isActive := false
    if !isActive {
        fmt.Println("Account is inactive")
    }
    
    // Checking for zero values (common Go pattern)
    // No null/nil for basic types, so check zero value
    var name string
    if name == "" {
        fmt.Println("Name is empty (zero value)")
    }
    
    var count int
    if count == 0 {
        fmt.Println("Count is zero (zero value)")
    }
}

// Helper function for demonstration
func getFileSize() int {
    return 2500
}