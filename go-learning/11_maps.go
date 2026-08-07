package main

import (
    "fmt"
    "sort"
)

func main() {
    // ============================================
    // MAPS - KEY-VALUE PAIRS
    // ============================================
    // Go's maps are hash tables
    // Like Python's dict, Java's HashMap, JavaScript's Map/Object
    // But simpler - no methods on the map type itself
    
    // ============================================
    // CREATING MAPS
    // ============================================
    
    fmt.Println("=== Creating maps ===")
    
    // Literal
    ages := map[string]int{
        "Alice":   25,
        "Bob":     30,
        "Charlie": 35,
    }
    fmt.Println("Literal:", ages)
    
    // make() - empty map
    scores := make(map[string]float64)
    scores["math"] = 95.5
    scores["science"] = 88.0
    fmt.Println("make:", scores)
    
    // Nil map - can read but NOT write
    var nilMap map[string]int
    // nilMap["key"] = 1  // PANIC! Cannot write to nil map
    fmt.Println("Nil map read:", nilMap["key"])  // Returns zero value (0)
    
    // ============================================
    // ACCESSING AND MODIFYING
    // ============================================
    
    fmt.Println("\n=== Access and modify ===")
    
    // Access value
    fmt.Println("Alice's age:", ages["Alice"])  // 25
    
    // Access non-existent key - returns zero value, no error!
    // Unlike Python's KeyError
    // Unlike Java's null (for reference types)
    fmt.Println("Unknown age:", ages["Unknown"])  // 0 (zero value for int)
    
    // Check if key exists with "comma ok" idiom
    age, exists := ages["Bob"]
    if exists {
        fmt.Println("Bob exists, age:", age)
    }
    
    age, exists = ages["Unknown"]
    if !exists {
        fmt.Println("Unknown doesn't exist")
    }
    
    // Modify value
    ages["Alice"] = 26
    fmt.Println("After modify:", ages)
    
    // Add new key-value
    ages["Diana"] = 28
    fmt.Println("After add:", ages)
    
    // Delete key
    delete(ages, "Charlie")
    fmt.Println("After delete:", ages)
    
    // Delete non-existent key - no error (unlike Python)
    delete(ages, "NonExistent")
    
    // ============================================
    // ITERATING OVER MAPS
    // ============================================
    // Order is NOT guaranteed (like Python < 3.7, Java's HashMap)
    // For ordered maps, need additional structure
    
    fmt.Println("\n=== Iteration ===")
    
    grades := map[string]string{
        "math":    "A",
        "science": "B",
        "english": "A",
        "history": "C",
    }
    
    // Basic iteration
    for key, value := range grades {
        fmt.Printf("%s: %s\n", key, value)
    }
    
    // Only keys
    fmt.Println("\nKeys only:")
    for key := range grades {
        fmt.Println(key)
    }
    
    // ============================================
    // ORDERED ITERATION
    // ============================================
    // Maps are unordered - sort keys first
    
    fmt.Println("\n=== Ordered iteration ===")
    
    // Collect keys
    keys := make([]string, 0, len(grades))
    for k := range grades {
        keys = append(keys, k)
    }
    
    // Sort keys
    sort.Strings(keys)
    
    // Iterate in order
    for _, k := range keys {
        fmt.Printf("%s: %s\n", k, grades[k])
    }
    
    // ============================================
    // MAP LENGTH
    // ============================================
    
    fmt.Println("\n=== Length ===")
    fmt.Println("Number of grades:", len(grades))  // 4
    
    // ============================================
    // MAPS WITH COMPLEX TYPES
    // ============================================
    
    fmt.Println("\n=== Complex types ===")
    
    // Map of slices
    userGroups := map[string][]string{
        "admin":  {"read", "write", "delete"},
        "editor": {"read", "write"},
        "viewer": {"read"},
    }
    fmt.Println("User groups:", userGroups)
    
    // Map of maps
    employees := map[string]map[string]string{
        "emp001": {
            "name": "John",
            "role": "Developer",
        },
        "emp002": {
            "name": "Jane",
            "role": "Manager",
        },
    }
    fmt.Println("Employees:", employees)
    
    // Nested access
    fmt.Println("emp001 name:", employees["emp001"]["name"])
    
    // ============================================
    // MAPS ARE REFERENCE TYPES
    // ============================================
    
    fmt.Println("\n=== Reference behavior ===")
    
    original := map[string]int{"a": 1, "b": 2}
    copy_map := original  // Same underlying data
    
    copy_map["a"] = 100
    fmt.Println("Original:", original)  // map[a:100 b:2] - changed!
    fmt.Println("Copy:", copy_map)      // map[a:100 b:2]
    
    // To actually copy, iterate and add
    deepCopy := make(map[string]int)
    for k, v := range original {
        deepCopy[k] = v
    }
    deepCopy["a"] = 999
    fmt.Println("Deep copy:", deepCopy)  // map[a:999 b:2]
    fmt.Println("Original after deep copy:", original)  // map[a:100 b:2] - unchanged
    
    // ============================================
    // CHECKING IF MAP IS EMPTY
    // ============================================
    
    fmt.Println("\n=== Empty check ===")
    
    emptyMap := map[string]int{}
    nilMap2 := map[string]int(nil)
    
    // Both have length 0
    fmt.Println("Empty map len:", len(emptyMap))
    fmt.Println("Nil map len:", len(nilMap2))
    
    // But they're different
    fmt.Println("Empty map is nil:", emptyMap == nil)  // false
    fmt.Println("Nil map is nil:", nilMap2 == nil)     // true
    
    // Both are safe to read
    fmt.Println("Read from empty:", emptyMap["key"])  // 0
    fmt.Println("Read from nil:", nilMap2["key"])     // 0
    
    // Only empty map is safe to write
    emptyMap["new"] = 1  // OK
    // nilMap2["new"] = 1  // PANIC!
    
    // ============================================
    // SETS IN GO
    // ============================================
    // Go has no built-in set type
    // Use map[T]bool or map[T]struct{} as set
    
    fmt.Println("\n=== Set implementation ===")
    
    // Using map[string]bool
    set := make(map[string]bool)
    
    // Add to set
    set["apple"] = true
    set["banana"] = true
    set["cherry"] = true
    
    // Check membership
    if set["apple"] {
        fmt.Println("apple is in set")
    }
    
    if !set["grape"] {
        fmt.Println("grape is not in set")
    }
    
    // Remove from set
    delete(set, "banana")
    fmt.Println("After remove banana:", set)
    
    // More memory-efficient set using struct{}
    // struct{} takes 0 bytes vs bool's 1 byte
    setEfficient := make(map[string]struct{})
    setEfficient["x"] = struct{}{}
    
    if _, exists := setEfficient["x"]; exists {
        fmt.Println("x is in efficient set")
    }
    
    // ============================================
    // COMMON MAP OPERATIONS
    // ============================================
    
    fmt.Println("\n=== Common operations ===")
    
    // Merge maps
    map1 := map[string]int{"a": 1, "b": 2}
    map2 := map[string]int{"b": 3, "c": 4}
    merged := make(map[string]int)
    
    for k, v := range map1 {
        merged[k] = v
    }
    for k, v := range map2 {
        merged[k] = v  // map2's "b" overwrites map1's "b"
    }
    fmt.Println("Merged:", merged)  // map[a:1 b:3 c:4]
    
    // Count occurrences
    words := []string{"apple", "banana", "apple", "cherry", "banana", "apple"}
    counts := make(map[string]int)
    for _, word := range words {
        counts[word]++
    }
    fmt.Println("Word counts:", counts)  // map[apple:3 banana:2 cherry:1]
}