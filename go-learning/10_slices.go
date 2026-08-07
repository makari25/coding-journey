package main

import "fmt"

func main() {
    // ============================================
    // SLICES - DYNAMIC ARRAYS
    // ============================================
    // Slices are Go's most common collection type
    // Like Python's lists, Java's ArrayList, JavaScript's arrays
    // But implemented differently - view into underlying array
    
    // ============================================
    // CREATING SLICES
    // ============================================
    
    fmt.Println("=== Creating slices ===")
    
    // Literal - most common way
    // No size specified (unlike arrays)
    fruits := []string{"apple", "banana", "cherry"}
    fmt.Println("Literal:", fruits)
    
    // make() - create slice with length and capacity
    // Unlike Java's new ArrayList<>(10) which sets initial capacity
    // Go's make separates length (actual elements) from capacity (underlying space)
    nums := make([]int, 5)       // length 5, capacity 5
    nums2 := make([]int, 3, 10)  // length 3, capacity 10
    fmt.Println("make([]int, 5):", nums, "len:", len(nums), "cap:", cap(nums))
    fmt.Println("make([]int, 3, 10):", nums2, "len:", len(nums2), "cap:", cap(nums2))
    
    // From array
    arr := [5]int{1, 2, 3, 4, 5}
    slice := arr[1:4]  // Elements at index 1, 2, 3 (exclusive end)
    fmt.Println("From array:", slice)  // [2 3 4]
    
    // Nil slice (like null in other languages)
    var nilSlice []int
    fmt.Println("Nil slice:", nilSlice, "is nil:", nilSlice == nil)
    
    // Empty slice (not nil, but empty)
    emptySlice := []int{}
    fmt.Println("Empty slice:", emptySlice, "is nil:", emptySlice == nil)
    
    // ============================================
    // LENGTH AND CAPACITY
    // ============================================
    // Length: number of elements in slice
    // Capacity: number of elements in underlying array
    // This concept doesn't exist in Python lists or Java ArrayList
    
    fmt.Println("\n=== Length vs Capacity ===")
    
    s := make([]int, 3, 10)
    fmt.Printf("Slice: %v, len: %d, cap: %d\n", s, len(s), cap(s))
    
    // Can append up to capacity without new allocation
    s = append(s, 4)
    fmt.Printf("After append: %v, len: %d, cap: %d\n", s, len(s), cap(s))
    
    // Once length exceeds capacity, new array is allocated
    // Capacity typically doubles
    s = append(s, 5, 6, 7, 8, 9, 10)  // Exceeds capacity of 10
    fmt.Printf("After exceeding cap: %v, len: %d, cap: %d\n", s, len(s), cap(s))
    
    // ============================================
    // APPEND - ADD ELEMENTS
    // ============================================
    // append() is the only way to add elements to a slice
    // It may return a NEW slice (if capacity exceeded)
    // Always capture the return value!
    
    fmt.Println("\n=== Append ===")
    
    var scores []int  // nil slice
    scores = append(scores, 100)   // [100]
    scores = append(scores, 95)    // [100, 95]
    scores = append(scores, 87, 92, 78)  // [100, 95, 87, 92, 78]
    fmt.Println("Scores:", scores)
    
    // Append another slice with ...
    moreScores := []int{88, 91, 85}
    scores = append(scores, moreScores...)
    fmt.Println("After appending slice:", scores)
    
    // ============================================
    // SLICING OPERATIONS
    // ============================================
    // slice[low:high] - elements from low (inclusive) to high (exclusive)
    // Like Python's slice notation but with colon (not double colon)
    
    fmt.Println("\n=== Slicing ===")
    
    data := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
    
    // Basic slice
    fmt.Println("data[2:5]:", data[2:5])    // [2 3 4]
    fmt.Println("data[:5]:", data[:5])      // [0 1 2 3 4] - from start
    fmt.Println("data[5:]:", data[5:])      // [5 6 7 8 9] - to end
    fmt.Println("data[:]:", data[:])        // [0 1 2 3 4 5 6 7 8 9] - full copy of view
    
    // Slicing doesn't copy - shares underlying array!
    // This is like Python's slice behavior
    slice1 := data[2:5]  // [2 3 4]
    slice1[0] = 100      // Modify slice
    fmt.Println("Original after slice modification:", data)  // [0 1 100 3 4 5 6 7 8 9]
    
    // ============================================
    // COPY - ACTUAL COPYING
    // ============================================
    // To actually copy elements, use copy()
    
    fmt.Println("\n=== Copy ===")
    
    original := []int{1, 2, 3, 4, 5}
    destination := make([]int, len(original))
    
    // copy returns number of elements copied
    count := copy(destination, original)
    fmt.Printf("Copied %d elements: %v\n", count, destination)
    
    // Modify destination - original unchanged
    destination[0] = 100
    fmt.Println("Original:", original)      // [1 2 3 4 5]
    fmt.Println("Destination:", destination) // [100 2 3 4 5]
    
    // Copy to smaller destination - truncates
    small := make([]int, 3)
    copy(small, original)
    fmt.Println("Copy to smaller:", small)  // [1 2 3]
    
    // ============================================
    // DELETING FROM SLICE
    // ============================================
    // Go has no built-in delete for slices
    // Use append with slicing to "remove" element
    
    fmt.Println("\n=== Deleting elements ===")
    
    items := []int{10, 20, 30, 40, 50}
    fmt.Println("Original:", items)
    
    // Delete element at index 2 (value 30)
    // Combine slice before and after the element
    index := 2
    items = append(items[:index], items[index+1:]...)
    fmt.Println("After delete:", items)  // [10 20 40 50]
    
    // Delete first element
    items = items[1:]
    fmt.Println("After delete first:", items)  // [20 40 50]
    
    // Delete last element
    items = items[:len(items)-1]
    fmt.Println("After delete last:", items)  // [20 40]
    
    // ============================================
    // SLICES ARE REFERENCE TYPES
    // ============================================
    // Unlike arrays, slices share underlying data
    
    fmt.Println("\n=== Reference behavior ===")
    
    s1 := []int{1, 2, 3}
    s2 := s1  // s2 points to same underlying array
    
    s2[0] = 100
    fmt.Println("s1:", s1)  // [100 2 3] - changed!
    fmt.Println("s2:", s2)  // [100 2 3]
    
    // ============================================
    // SLICE TRICKS
    // ============================================
    
    // Remove duplicates (inefficient but simple)
    fmt.Println("\n=== Remove duplicates ===")
    dups := []int{1, 2, 2, 3, 3, 3, 4}
    unique := []int{}
    seen := make(map[int]bool)
    for _, v := range dups {
        if !seen[v] {
            seen[v] = true
            unique = append(unique, v)
        }
    }
    fmt.Println("Unique:", unique)  // [1 2 3 4]
    
    // Filter slice
    fmt.Println("\n=== Filter ===")
    numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
    var evens []int
    for _, n := range numbers {
        if n%2 == 0 {
            evens = append(evens, n)
        }
    }
    fmt.Println("Evens:", evens)  // [2 4 6 8 10]
}