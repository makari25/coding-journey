package main

import "fmt"

func main() {
    // ============================================
    // POINTERS - MEMORY ADDRESSES
    // ============================================
    // Go has pointers like C/C++ but safer:
    // - No pointer arithmetic (unlike C)
    // - No dangling pointers (garbage collected)
    // - No pointer to pointer chains (rarely needed)
    
    // ============================================
    // BASIC POINTER OPERATIONS
    // ============================================
    
    fmt.Println("=== Basic pointers ===")
    
    x := 42
    // & gets the address of x (like C's & operator)
    ptr := &x
    
    fmt.Println("Value of x:", x)          // 42
    fmt.Println("Address of x:", ptr)      // 0xc000...
    fmt.Println("Value at ptr:", *ptr)     // 42 - * dereferences
    
    // Type of pointer
    fmt.Printf("Type of x: %T\n", x)      // int
    fmt.Printf("Type of ptr: %T\n", ptr)  // *int
    
    // ============================================
    // MODIFYING THROUGH POINTERS
    // ============================================
    
    fmt.Println("\n=== Modify through pointer ===")
    
    y := 100
    p := &y
    
    *p = 200  // Modify y through pointer
    fmt.Println("y after *p = 200:", y)  // 200
    
    // ============================================
    // POINTER ZERO VALUE IS NIL
    // ============================================
    // Unlike C where uninitialized pointer has garbage value
    // Go's nil pointers are safe to check but crash on dereference
    
    fmt.Println("\n=== Nil pointer ===")
    
    var nilPtr *int
    fmt.Println("Nil pointer:", nilPtr)          // <nil>
    fmt.Println("Nil pointer is nil:", nilPtr == nil)  // true
    
    // *nilPtr = 10  // PANIC! Cannot dereference nil pointer
    // This is safer than C where it might silently corrupt memory
    
    // Always check for nil before dereferencing
    if nilPtr != nil {
        fmt.Println(*nilPtr)
    } else {
        fmt.Println("Pointer is nil, skipping dereference")
    }
    
    // ============================================
    // POINTERS WITH FUNCTIONS
    // ============================================
    // Go passes everything by value
    // To modify original variable, use pointer
    
    fmt.Println("\n=== Pointers with functions ===")
    
    a := 10
    b := 20
    
    // Without pointer - original unchanged
    noPointerSwap(a, b)
    fmt.Println("After noPointerSwap:", a, b)  // 10 20 - unchanged
    
    // With pointer - original changed
    pointerSwap(&a, &b)
    fmt.Println("After pointerSwap:", a, b)    // 20 10 - swapped!
    
    // ============================================
    // new() FUNCTION
    // ============================================
    // new(T) creates a pointer to a zero-valued T
    // Equivalent to: var p *T = new(T)
    
    fmt.Println("\n=== new() function ===")
    
    // Using new
    p1 := new(int)
    *p1 = 42
    fmt.Println("new(int):", *p1)
    
    // Using var (equivalent)
    var p2 *int = new(int)
    *p2 = 42
    fmt.Println("var *int = new(int):", *p2)
    
    // new() vs make() - IMPORTANT DISTINCTION
    // new() returns *T (pointer to T)
    // make() returns T (the value itself, initialized)
    // Use new() for value types (int, struct)
    // Use make() for reference types (slice, map, channel)
    
    // ============================================
    // POINTERS TO STRUCTS
    // ============================================
    // Go automatically dereferences struct pointers
    // Unlike C where you need -> operator
    // Go uses . for both value and pointer access
    
    fmt.Println("\n=== Pointers to structs ===")
    
    type Person struct {
        Name string
        Age  int
    }
    
    // Create struct
    p1_person := Person{Name: "Alice", Age: 25}
    fmt.Println("Value:", p1_person.Name)
    
    // Pointer to struct
    p2_person := &Person{Name: "Bob", Age: 30}
    fmt.Println("Pointer:", p2_person.Name)  // No -> needed!
    
    // Modify through pointer
    p2_person.Age = 31  // Same syntax as value
    fmt.Println("Modified:", p2_person.Age)
    
    // In C, you'd write: p2_person->Age = 31
    // Go automatically converts p2_person.Age to (*p2_person).Age
    
    // ============================================
    // POINTERS ARE NOT THE SAME AS REFERENCES
    // ============================================
    // C++ has references (& in function params) that are aliases
    // Go pointers are actual memory addresses
    // You can reassign a pointer to point elsewhere (unlike C++ references)
    
    fmt.Println("\n=== Pointer reassignment ===")
    
    val1 := 100
    val2 := 200
    
    p3 := &val1
    fmt.Println("*p3:", *p3)  // 100
    
    p3 = &val2  // Reassign pointer
    fmt.Println("*p3:", *p3)  // 200
    
    // ============================================
    // FUNCTION RETURNING POINTER
    // ============================================
    // Safe in Go due to garbage collection
    // In C, returning pointer to local variable is undefined behavior
    
    fmt.Println("\n=== Return pointer from function ===")
    
    result := createInt(42)
    fmt.Println("From function:", *result)  // 42
    
    // ============================================
    // WHEN TO USE POINTERS
    // ============================================
    
    fmt.Println("\n=== Pointer usage guidelines ===")
    
    // USE pointers when:
    // 1. You need to modify the original value
    // 2. Avoiding copying large structs
    // 3. Optional values (nil means "no value")
    
    // AVOID pointers when:
    // 1. Value is small (int, bool, etc.)
    // 2. No modification needed
    // 3. Simplicity is preferred
    
    // Example: large struct
    type BigStruct struct {
        Data [1000]int
    }
    
    big := BigStruct{}
    processBig(&big)  // Pass pointer to avoid copying 8000 bytes
    fmt.Println("First element:", big.Data[0])
}

// Function that doesn't modify original
func noPointerSwap(a, b int) {
    a, b = b, a  // Only swaps local copies
}

// Function that modifies original using pointers
func pointerSwap(a, b *int) {
    *a, *b = *b, *a  // Swaps values at the addresses
}

// Safe to return pointer - Go handles memory
func createInt(value int) *int {
    x := value
    return &x  // Safe! Go's escape analysis moves x to heap
}

// Pass large struct by pointer
func processBig(b *BigStruct) {
    b.Data[0] = 999  // Modify original
}