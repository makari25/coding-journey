package main

import "fmt"

func main() {
    // ============================================
    // ARITHMETIC OPERATORS
    // ============================================
    // Same as most languages: +, -, *, /, %
    
    a, b := 10, 3
    
    fmt.Println("=== Arithmetic Operators ===")
    fmt.Println("Addition:", a+b)       // 13
    fmt.Println("Subtraction:", a-b)    // 7
    fmt.Println("Multiplication:", a*b) // 30
    fmt.Println("Division:", a/b)       // 3 (integer division, like C/Java)
    fmt.Println("Modulus:", a%b)        // 1
    
    // NOTE: Integer division truncates (like C/Java, unlike Python 3)
    // Python 3: 10/3 = 3.333...
    // Go: 10/3 = 3
    
    // For float division, use float types
    fmt.Println("Float division:", float64(a)/float64(b)) // 3.333...
    
    // Increment/Decrement - STATEMENT only, not EXPRESSION
    // Unlike C/Java where x = i++ is valid
    // In Go: i++ is a statement, cannot be used in expression
    i := 10
    i++    // Valid - increments i to 11
    // j := i++  // ERROR: i++ is not an expression
    // i-- is also valid
    i--    // Back to 10
    
    fmt.Println("After i++ then i--:", i)
    
    // ============================================
    // COMPARISON OPERATORS
    // ============================================
    // Same as other languages: ==, !=, <, >, <=, >=
    // Unlike JavaScript: == doesn't do type coercion
    // Unlike Python: Can compare different numeric types directly
    
    fmt.Println("\n=== Comparison Operators ===")
    fmt.Println("10 == 10:", 10 == 10)   // true
    fmt.Println("10 != 3:", 10 != 3)     // true
    fmt.Println("10 > 3:", 10 > 3)       // true
    fmt.Println("10 < 3:", 10 < 3)       // false
    
    // Go allows comparing different numeric types
    // Unlike Java where int == long requires casting
    fmt.Println("int32 == int64:", int32(10) == int64(10)) // true
    
    // ============================================
    // LOGICAL OPERATORS
    // ============================================
    // Only work on booleans (unlike C where non-zero is true)
    
    fmt.Println("\n=== Logical Operators ===")
    fmt.Println("true && false:", true && false) // false (AND)
    fmt.Println("true || false:", true || false) // true (OR)
    fmt.Println("!true:", !true)                 // false (NOT)
    
    // Short-circuit evaluation (same as most languages)
    // In "a && b", if a is false, b is not evaluated
    // In "a || b", if a is true, b is not evaluated
    
    // ============================================
    // BITWISE OPERATORS
    // ============================================
    // Same as C/Java: &, |, ^, <<, >>, &^
    
    fmt.Println("\n=== Bitwise Operators ===")
    var x uint8 = 0b11001100  // Binary literal (Go 1.13+)
    var y uint8 = 0b10101010
    
    fmt.Printf("x = %08b (%d)\n", x, x)
    fmt.Printf("y = %08b (%d)\n", y, y)
    fmt.Printf("x & y  = %08b (AND)\n", x&y)
    fmt.Printf("x | y  = %08b (OR)\n", x|y)
    fmt.Printf("x ^ y  = %08b (XOR)\n", x^y)
    fmt.Printf("x &^ y = %08b (AND NOT - unique to Go!)\n", x&^y)
    fmt.Printf("x << 2 = %08b (Left Shift)\n", x<<2)
    fmt.Printf("x >> 2 = %08b (Right Shift)\n", x>>2)
    
    // &^ (bit clear / AND NOT) - unique to Go
    // For each bit: if y's bit is 1, result is 0; otherwise, x's bit
    
    // ============================================
    // ASSIGNMENT OPERATORS
    // ============================================
    // Go has: =, :=, +=, -=, *=, /=, %=, &=, |=, ^=, <<=, >>=
    // But NO ++=, --= (because ++ and -- are statements, not expressions)
    
    p := 10
    p += 5   // p = p + 5
    p -= 2   // p = p - 2
    p *= 3   // p = p * 3
    fmt.Println("\n=== Assignment Operators ===")
    fmt.Println("After +=, -=, *=:", p) // (10+5-2)*3 = 39
    
    // ============================================
    // ADDRESS AND POINTER OPERATORS
    // ============================================
    value := 42
    ptr := &value  // & gets address (like C)
    
    fmt.Println("\n=== Pointer Operators ===")
    fmt.Println("Value:", value)
    fmt.Println("Address:", ptr)
    fmt.Println("Dereference:", *ptr)  // * dereferences (like C)
}