fun main() {
    // Arithmetic operators are identical to Java/C++/Go
    val sum = 10 + 5
    val diff = 10 - 5
    val product = 10 * 5
    val quotient = 10 / 3     // Integer division (3), like Java/C/Go
    val remainder = 10 % 3    // 1
    
    // Float division requires floats
    val floatDiv = 10.0 / 3  // 3.333...
    
    // ============================================
    // COMPARISON OPERATORS
    // ============================================
    // Same as most languages: ==, !=, <, >, <=, >=
    // MAJOR DIFFERENCE: '==' calls .equals() in Kotlin!
    // In Java, '==' checks memory reference for objects. You must use .equals()
    // In Kotlin, '==' is structurally safe by default.
    val s1 = "Hello"
    val s2 = "Hello"
    println(s1 == s2) // true (compares values, unlike Java's object ==)
    
    // ============================================
    // RANGE OPERATOR (Unique & Powerful!)
    // ============================================
    // '..' creates a closed range (inclusive)
    // Unlike Python's range(1, 5) which is exclusive of 5
    // Like Go doesn't have a built-in range operator for loops
    
    val range1 = 1..5         // 1, 2, 3, 4, 5
    val range2 = 1 until 5    // 1, 2, 3, 4 (exclusive of 5, like Python)
    val range3 = 5 downTo 1   // 5, 4, 3, 2, 1 (descending)
    val range4 = 1..10 step 2 // 1, 3, 5, 7, 9
    
    // 'in' operator to check membership (like Python)
    println(3 in range1)      // true
    println(6 in range1)      // false
    
    // ============================================
    // BITWISE OPERATORS
    // ============================================
    // Unlike C/Java/Go which use && || for logical and & | for bitwise,
    // Kotlin uses named functions for bitwise operations (less confusing)
    val a = 5 // 0101
    val b = 3 // 0011
    println(a and b)   // 1 (0001)  - equivalent to a & b in C/Java
    println(a or b)    // 7 (0111)  - equivalent to a | b in C/Java
    println(a xor b)   // 6 (0110)  - equivalent to a ^ b in C/Java
    println(a.inv())   // Inverts bits
}