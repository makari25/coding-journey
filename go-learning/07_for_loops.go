package main

import "fmt"

func main() {
    // ============================================
    // GO HAS ONLY ONE LOOP: for
    // ============================================
    // Unlike C/Java which have for, while, do-while
    // Unlike Python which has for, while
    // Go's single for keyword handles all loop patterns
    
    // ============================================
    // CLASSIC FOR LOOP (C-style)
    // ============================================
    // Same as C/Java but NO parentheses around conditions
    
    fmt.Println("=== Classic for loop ===")
    for i := 0; i < 5; i++ {
        fmt.Print(i, " ")  // 0 1 2 3 4
    }
    fmt.Println()
    
    // This would be ERROR (unnecessary parentheses):
    // for (i := 0; i < 5; i++) { ... }
    
    // ============================================
    // WHILE-STYLE LOOP (for with only condition)
    // ============================================
    // Go doesn't have "while" keyword
    // Use "for" with just a condition
    
    fmt.Println("\n=== While-style loop ===")
    count := 0
    for count < 5 {
        fmt.Print(count, " ")  // 0 1 2 3 4
        count++
    }
    fmt.Println()
    
    // Equivalent Python:
    // while count < 5:
    //     print(count)
    //     count += 1
    
    // ============================================
    // INFINITE LOOP
    // ============================================
    // Use for with no conditions (like while(true) in other languages)
    
    fmt.Println("\n=== Infinite loop with break ===")
    infinite := 0
    for {
        infinite++
        if infinite > 3 {
            break  // Exit the loop
        }
        fmt.Print(infinite, " ")  // 1 2 3
    }
    fmt.Println()
    
    // Other languages:
    // Java: while (true) { ... }
    // Python: while True: ...
    // Go: for { ... }
    
    // ============================================
    // FOR-RANGE LOOP (Iterating over collections)
    // ============================================
    // This is Go's equivalent to:
    // - Python's "for x in iterable"
    // - Java's "for (x : collection)" (enhanced for)
    // - JavaScript's "for...of"
    
    // Range over slice/array
    fmt.Println("\n=== Range over slice ===")
    fruits := []string{"apple", "banana", "cherry"}
    for index, value := range fruits {
        fmt.Printf("Index %d: %s\n", index, value)
    }
    
    // If you only need value (ignore index with _)
    // _ is Go's blank identifier (like Python's _)
    fmt.Println("\n=== Range - value only ===")
    for _, fruit := range fruits {
        fmt.Println(fruit)
    }
    
    // If you only need index
    fmt.Println("\n=== Range - index only ===")
    for i := range fruits {
        fmt.Println(i)
    }
    
    // Range over string (gives index and rune)
    // Unlike Python where for char in string gives characters
    // Go gives byte index and rune (character)
    fmt.Println("\n=== Range over string ===")
    for i, char := range "Hello" {
        fmt.Printf("Position %d: %c\n", i, char)
    }
    
    // Range over map (gives key and value)
    fmt.Println("\n=== Range over map ===")
    ages := map[string]int{"Alice": 25, "Bob": 30, "Charlie": 35}
    for name, age := range ages {
        fmt.Printf("%s is %d years old\n", name, age)
    }
    // Note: Map iteration order is NOT guaranteed (like Python dicts before 3.7)
    
    // Range over channel (receives values until channel is closed)
    // Will see this in channels section
    
    // ============================================
    // CONTINUE STATEMENT
    // ============================================
    // Skip current iteration (same as other languages)
    
    fmt.Println("\n=== Continue ===")
    for i := 0; i < 10; i++ {
        if i%2 == 0 {
            continue  // Skip even numbers
        }
        fmt.Print(i, " ")  // 1 3 5 7 9
    }
    fmt.Println()
    
    // ============================================
    // LABELS AND BREAK/CONTINUE WITH LABELS
    // ============================================
    // Go allows labeled breaks to break out of nested loops
    // Unlike Java, Go doesn't have labeled continue in same way
    // But labeled break is very useful
    
    fmt.Println("\n=== Labeled break ===")
outer:
    for i := 0; i < 3; i++ {
        for j := 0; j < 3; j++ {
            if i == 1 && j == 1 {
                break outer  // Break out of BOTH loops
            }
            fmt.Printf("(%d,%d) ", i, j)
        }
    }
    fmt.Println("\nBroke out at (1,1)")
    
    // Without label, break only exits inner loop:
    fmt.Println("\n=== Unlabeled break ===")
    for i := 0; i < 3; i++ {
        for j := 0; j < 3; j++ {
            if j == 1 {
                break  // Only breaks inner loop
            }
            fmt.Printf("(%d,%d) ", i, j)
        }
    }
    fmt.Println()
    
    // ============================================
    // COMMON PATTERNS
    // ============================================
    
    // Iterating with step other than 1
    fmt.Println("\n=== Step by 2 ===")
    for i := 0; i < 10; i += 2 {
        fmt.Print(i, " ")  // 0 2 4 6 8
    }
    fmt.Println()
    
    // Reverse iteration
    fmt.Println("\n=== Reverse ===")
    for i := 4; i >= 0; i-- {
        fmt.Print(i, " ")  // 4 3 2 1 0
    }
    fmt.Println()
    
    // Multiple variables in for
    fmt.Println("\n=== Multiple vars ===")
    for i, j := 0, 10; i < j; i, j = i+1, j-1 {
        fmt.Printf("(%d,%d) ", i, j)  // (0,10) (1,9) (2,8) (3,7) (4,6)
    }
    fmt.Println()
}