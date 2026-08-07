package main

import "fmt"

func main() {
    // ============================================
    // ARRAYS IN GO - FIXED SIZE
    // ============================================
    // Unlike Python lists or Java ArrayLists, Go arrays are FIXED SIZE
    // Size is part of the type: [5]int is different from [10]int
    // This is like C arrays but safer (bounds checked)
    
    // ============================================
    // DECLARING ARRAYS
    // ============================================
    
    // Declare with size and type - zero values initialized
    // Unlike C: Go initializes all elements to zero
    var numbers [5]int
    fmt.Println("Zero-initialized:", numbers)  // [0 0 0 0 0]
    
    // Declare and initialize
    primes := [5]int{2, 3, 5, 7, 11}
    fmt.Println("Initialized:", primes)  // [2 3 5 7 11]
    
    // Let compiler count elements with ...
    // Like C99's designated initializers
    // This is NOT slices - still fixed size
    fruits := [...]string{"apple", "banana", "cherry"}
    fmt.Println("Compiler-counted:", fruits)
    fmt.Println("Length:", len(fruits))  // 3
    
    // ============================================
    // ACCESSING ELEMENTS
    // ============================================
    // Zero-indexed like most languages
    
    fmt.Println("\n=== Accessing elements ===")
    fmt.Println("First:", primes[0])   // 2
    fmt.Println("Last:", primes[4])    // 11
    
    // Modify element
    primes[0] = 13
    fmt.Println("Modified:", primes)   // [13 3 5 7 11]
    
    // ============================================
    // ARRAY SIZE IS PART OF TYPE
    // ============================================
    // This is UNIQUE to Go and important to understand
    // [3]int and [5]int are DIFFERENT types
    
    var arr1 [3]int
    var arr2 [5]int
    
    // This would ERROR: arr1 = arr2
    // Even though both are int arrays, different sizes = different types
    
    fmt.Println("\n=== Size is part of type ===")
    fmt.Printf("Type of arr1: %T\n", arr1)  // [3]int
    fmt.Printf("Type of arr2: %T\n", arr2)  // [5]int
    
    // ============================================
    // ITERATING OVER ARRAYS
    // ============================================
    
    fmt.Println("\n=== Iteration ===")
    
    colors := [4]string{"red", "green", "blue", "yellow"}
    
    // Traditional for loop
    for i := 0; i < len(colors); i++ {
        fmt.Printf("Index %d: %s\n", i, colors[i])
    }
    
    // Range loop (preferred)
    for i, color := range colors {
        fmt.Printf("Range - %d: %s\n", i, color)
    }
    
    // ============================================
    // MULTI-DIMENSIONAL ARRAYS
    // ============================================
    // Like C/Java but syntax slightly different
    
    fmt.Println("\n=== 2D Arrays ===")
    
    // Declare 2x3 array
    var matrix [2][3]int
    fmt.Println("Zero 2D:", matrix)
    
    // Initialize 2D array
    grid := [3][3]int{
        {1, 2, 3},
        {4, 5, 6},
        {7, 8, 9},
    }
    fmt.Println("Grid:", grid)
    
    // Access 2D element
    fmt.Println("Center:", grid[1][1])  // 5
    
    // Iterate 2D array
    for i := 0; i < 3; i++ {
        for j := 0; j < 3; j++ {
            fmt.Printf("%d ", grid[i][j])
        }
        fmt.Println()
    }
    
    // ============================================
    // ARRAYS ARE VALUE TYPES
    // ============================================
    // Unlike most languages, assigning an array COPIES it
    // This is different from:
    // - Python: lists are reference types
    // - Java: arrays are reference types
    // - JavaScript: arrays are reference types
    // - C/C++: arrays decay to pointers (mostly)
    
    fmt.Println("\n=== Arrays are value types ===")
    
    original := [3]int{1, 2, 3}
    copy := original  // Full copy!
    
    copy[0] = 100
    
    fmt.Println("Original:", original)  // [1 2 3] - unchanged!
    fmt.Println("Copy:", copy)         // [100 2 3]
    
    // To get reference behavior, use pointers
    // (But usually you'd use slices instead - covered next)
    
    // ============================================
    // COMPARING ARRAYS
    // ============================================
    // Arrays can be compared with == and !=
    // This is convenient - no manual comparison needed
    
    fmt.Println("\n=== Comparing arrays ===")
    
    a1 := [3]int{1, 2, 3}
    a2 := [3]int{1, 2, 3}
    a3 := [3]int{1, 2, 4}
    
    fmt.Println("a1 == a2:", a1 == a2)  // true
    fmt.Println("a1 == a3:", a1 == a3)  // false
    
    // ============================================
    // WHEN TO USE ARRAYS VS SLICES
    // ============================================
    // Arrays: Use when size is KNOWN at compile time and FIXED
    // - Hash table buckets
    // - Fixed-size buffers
    // - Matrix operations
    // - Cryptographic blocks
    
    // Slices: Use for almost everything else (more common)
    // - Dynamic collections
    // - When size might change
    // - Function parameters (use []T not [N]T)
    
    // In practice, slices are used ~95% of the time
}