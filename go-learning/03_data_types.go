package main

import (
    "fmt"
    "reflect"  // For getting type at runtime
    "unsafe"   // For getting size of types
)

func main() {
    // ============================================
    // INTEGER TYPES
    // ============================================
    // Go has specific-sized integers unlike Python (unlimited) or Java (fixed)
    // This gives precise control over memory usage
    
    var i int = 42           // Platform dependent: 32-bit on 32-bit OS, 64-bit on 64-bit
    var i8 int8 = 127        // -128 to 127 (1 byte)
    var i16 int16 = 32767    // -32768 to 32767 (2 bytes)
    var i32 int32 = 2147483647 // (4 bytes) - same as Java's int
    var i64 int64 = 9223372036854775807 // (8 bytes) - same as Java's long
    
    // Unsigned integers - only positive values
    var ui uint = 42         // unsigned int
    var ui8 uint8 = 255      // 0 to 255 (1 byte) - same as byte
    var ui16 uint16 = 65535  // (2 bytes)
    var ui32 uint32 = 4294967295 // (4 bytes)
    var ui64 uint64 = 18446744073709551615 // (8 bytes)
    
    // byte is alias for uint8 - used for raw data
    var b byte = 'A'         // Stores ASCII value: 65
    
    // rune is alias for int32 - represents Unicode code point
    // Unlike C's char (1 byte), rune handles all Unicode characters
    var r rune = '世'        // Can store any Unicode character
    
    fmt.Println("=== Integers ===")
    fmt.Println("int sizes:", unsafe.Sizeof(i), "bytes")
    fmt.Println("int8 max:", i8, "size:", unsafe.Sizeof(i8), "bytes")
    fmt.Println("byte (uint8):", b, "rune (int32):", r, string(r))
    
    // ============================================
    // FLOATING POINT TYPES
    // ============================================
    // Unlike Python which has just "float", Go has two sizes
    // Similar to: C/C++ float and double
    
    var f32 float32 = 3.14    // 32-bit (6-7 decimal digits precision)
    var f64 float64 = 3.141592653589793 // 64-bit (15-16 decimal digits)
    
    // Default floating point literal is float64
    // This is different from C where it's double, but same concept
    
    fmt.Println("\n=== Floats ===")
    fmt.Println("float32:", f32, "size:", unsafe.Sizeof(f32))
    fmt.Println("float64:", f64, "size:", unsafe.Sizeof(f64))
    
    // ============================================
    // COMPLEX NUMBERS (Unique to Go!)
    // ============================================
    // Go has built-in complex number support
    // Python has this via "complex" type, Java/C++ need libraries
    
    var c64 complex64 = 1 + 2i    // 32-bit real + imaginary
    var c128 complex128 = 3 + 4i  // 64-bit real + imaginary
    
    fmt.Println("\n=== Complex Numbers ===")
    fmt.Println("complex64:", c64, "real:", real(c64), "imag:", imag(c64))
    fmt.Println("complex128:", c128)
    
    // ============================================
    // BOOLEAN TYPE
    // ============================================
    // Unlike C (where bool is int), Go has true boolean type
    // Similar to: Java's boolean, Python's bool
    // Cannot convert implicitly to/from int (unlike C/C++)
    
    var isTrue bool = true
    var isFalse bool = false
    
    // This would be ERROR in Go (unlike C):
    // var x int = isTrue  // Cannot use bool as int
    
    fmt.Println("\n=== Boolean ===")
    fmt.Println(isTrue, isFalse)
    
    // ============================================
    // STRING TYPE
    // ============================================
    // Strings are immutable sequences of bytes (UTF-8 encoded)
    // Unlike C: No null terminator, no char arrays
    // Unlike Java: Not objects, no String class methods
    // Unlike Python: Not Unicode code points, but UTF-8 bytes
    
    var str1 string = "Hello"
    var str2 string = "World"
    
    // String concatenation with + operator
    // Unlike Java's StringBuilder, Go's + is efficient for simple cases
    combined := str1 + " " + str2
    
    // String length in bytes (not characters!)
    // This is different from Python's len() which counts characters
    // Go's len() counts bytes since strings are UTF-8
    asciiStr := "Hello"
    utf8Str := "世界"  // Each Chinese char is 3 bytes in UTF-8
    
    fmt.Println("\n=== Strings ===")
    fmt.Println(combined)
    fmt.Println("ASCII len:", len(asciiStr))   // 5
    fmt.Println("UTF-8 len:", len(utf8Str))    // 6 (2 chars × 3 bytes each)
    
    // To count characters (runes), use utf8.RuneCountInString()
    // This is like Python's len()
    
    // String indexing gives byte, not character
    // Unlike Python where s[0] gives first character
    fmt.Println("First byte of 'Hello':", asciiStr[0]) // 72 (ASCII for 'H')
    fmt.Printf("As char: %c\n", asciiStr[0])
    
    // Iterating over string - use range to get runes (characters)
    // Unlike Python's for char in string
    // Go's range gives index AND rune
    fmt.Println("Iterating string:")
    for index, runeValue := range utf8Str {
        fmt.Printf("Index: %d, Rune: %c, Unicode: %U\n", index, runeValue, runeValue)
    }
    
    // ============================================
    // TYPE CONVERSION
    // ============================================
    // Go requires EXPLICIT type conversion
    // Unlike C/C++ which allow implicit conversion
    // Unlike Python/JavaScript which are dynamically typed
    
    var myInt int = 42
    var myFloat float64 = float64(myInt)  // Explicit conversion required
    var myString string = string(rune(myInt))  // int -> rune -> string
    
    // This would ERROR: var x float64 = myInt
    // Must write: var x float64 = float64(myInt)
    
    fmt.Println("\n=== Type Conversion ===")
    fmt.Println("int to float64:", myFloat)
    fmt.Println("int to string:", myString)
    
    // ============================================
    // USING REFLECT TO CHECK TYPES
    // ============================================
    // reflect.TypeOf() - like Python's type() function
    // But rarely needed in Go due to static typing
    
    fmt.Println("\n=== Type Checking ===")
    fmt.Println("Type of 42:", reflect.TypeOf(42))
    fmt.Println("Type of 3.14:", reflect.TypeOf(3.14))
    fmt.Println("Type of 'hello':", reflect.TypeOf("hello"))
    fmt.Println("Type of true:", reflect.TypeOf(true))
}