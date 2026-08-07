package main

import (
    "fmt"
    "time"
)

func main() {
    // ============================================
    // STRUCTS - CUSTOM TYPES
    // ============================================
    // Go's structs are like C structs but with methods
    // Unlike Java classes: no inheritance, no constructors
    // Unlike Python classes: simpler, no magic methods
    // Focus on composition over inheritance
    
    // ============================================
    // DEFINING AND CREATING STRUCTS
    // ============================================
    
    fmt.Println("=== Creating structs ===")
    
    // Method 1: Named fields with values
    p1 := Person{
        Name: "Alice",
        Age:  25,
    }
    fmt.Println("Named fields:", p1)
    
    // Method 2: Positional (must provide ALL fields in order)
    // NOT RECOMMENDED - hard to read, breaks if field order changes
    p2 := Person{"Bob", 30}
    fmt.Println("Positional:", p2)
    
    // Method 3: Zero value then set fields
    var p3 Person
    p3.Name = "Charlie"
    p3.Age = 35
    fmt.Println("Zero value then set:", p3)
    
    // Method 4: Using new() - returns pointer
    p4 := new(Person)
    p4.Name = "Diana"
    p4.Age = 28
    fmt.Println("Using new():", *p4)
    
    // Method 5: Address of literal - most common for pointers
    p5 := &Person{
        Name: "Eve",
        Age:  22,
    }
    fmt.Println("Pointer to literal:", p5.Name)  // Auto-dereference
    
    // ============================================
    // ACCESSING FIELDS
    // ============================================
    
    fmt.Println("\n=== Accessing fields ===")
    
    fmt.Println("Name:", p1.Name)
    fmt.Println("Age:", p1.Age)
    
    // Modify field
    p1.Age = 26
    fmt.Println("After modify:", p1.Age)
    
    // ============================================
    // ANONYMOUS STRUCTS
    // ============================================
    // Structs without named type - useful for one-off data
    
    fmt.Println("\n=== Anonymous structs ===")
    
    // Like JavaScript objects or Python's namedtuple
    point := struct {
        X int
        Y int
    }{X: 10, Y: 20}
    
    fmt.Println("Point:", point)
    
    // Common use: API responses
    response := struct {
        Status  int
        Message string
        Data    interface{}
    }{
        Status:  200,
        Message: "OK",
        Data:    p1,
    }
    fmt.Println("Response:", response)
    
    // ============================================
    // EMBEDDED STRUCTS (COMPOSITION)
    // ============================================
    // Go's way of code reuse - no inheritance!
    // Embedded struct's fields are "promoted" to outer struct
    
    fmt.Println("\n=== Embedded structs ===")
    
    // Employee has all fields of Person (promoted)
    emp := Employee{
        Person: Person{Name: "Frank", Age: 40},
        Title:  "Developer",
        Salary: 75000,
    }
    
    // Access promoted fields directly
    fmt.Println("Name (promoted):", emp.Name)    // Works! No emp.Person.Name needed
    fmt.Println("Age (promoted):", emp.Age)
    fmt.Println("Title:", emp.Title)
    
    // Can still access through embedded struct
    fmt.Println("Name (explicit):", emp.Person.Name)
    
    // Modify promoted field
    emp.Name = "Frank Jr."
    fmt.Println("After modify:", emp.Name)
    
    // ============================================
    // STRUCT TAGS
    // ============================================
    // Metadata attached to fields using backtick strings
    // Used by JSON, XML, database, validation packages
    
    fmt.Println("\n=== Struct tags ===")
    
    user := User{
        ID:        1,
        Email:     "user@example.com",
        Password:  "secret123",
        CreatedAt: time.Now(),
    }
    
    // Tags don't affect Go code, but other packages read them
    // JSON package uses `json:"fieldname"` to determine JSON keys
    // `-` means ignore this field in JSON
    
    // We'll see JSON marshaling in detail later
    fmt.Printf("User struct: %+v\n", user)
    
    // ============================================
    // COMPARING STRUCTS
    // ============================================
    // Structs are comparable if all fields are comparable
    
    fmt.Println("\n=== Comparing structs ===")
    
    a := Point{X: 1, Y: 2}
    b := Point{X: 1, Y: 2}
    c := Point{X: 1, Y: 3}
    
    fmt.Println("a == b:", a == b)  // true - all fields equal
    fmt.Println("a == c:", a == c)  // false - Y differs
    
    // Cannot compare structs with non-comparable fields (slices, maps)
    
    // ============================================
    // STRUCTS ARE VALUE TYPES
    // ============================================
    
    fmt.Println("\n=== Value type behavior ===")
    
    original := Person{Name: "Original", Age: 100}
    copy := original  // Full copy!
    
    copy.Name = "Copy"
    fmt.Println("Original:", original.Name)  // "Original" - unchanged
    fmt.Println("Copy:", copy.Name)          // "Copy"
    
    // ============================================
    // NESTED STRUCTS
    // ============================================
    
    fmt.Println("\n=== Nested structs ===")
    
    address := Address{
        Street:  "123 Main St",
        City:    "Springfield",
        Country: "USA",
    }
    
    customer := Customer{
        Name:    "John Doe",
        Email:   "john@example.com",
        Address: address,  // Nested, not embedded
    }
    
    // Must access through nested struct name
    fmt.Println("City:", customer.Address.City)
    // customer.City  // ERROR - not promoted because it's named field
    
    // ============================================
    // POINTER FIELDS IN STRUCTS
    // ============================================
    
    fmt.Println("\n=== Pointer fields ===")
    
    company := Company{
        Name:    "Acme Corp",
        CEO:     &Person{Name: "CEO Name", Age: 50},
    }
    
    // Access pointer field - auto-dereference
    fmt.Println("CEO Name:", company.CEO.Name)
    
    // Nil pointer field is valid
    company2 := Company{Name: "Empty Corp"}
    fmt.Println("CEO is nil:", company2.CEO == nil)
    // company2.CEO.Name  // PANIC if CEO is nil!
}

// ============================================
// STRUCT DEFINITIONS
// ============================================

// Basic struct - fields are exported (capitalized) or unexported (lowercase)
type Person struct {
    Name string // Exported - accessible from other packages
    Age  int    // Exported
}

// Point struct for comparison example
type Point struct {
    X, Y int  // Multiple fields on same line
}

// Employee embeds Person (composition, not inheritance)
type Employee struct {
    Person        // Embedded (anonymous) - fields promoted
    Title  string // Regular field
    Salary int
}

// User with struct tags (used by JSON and other packages)
type User struct {
    ID        int       `json:"id"`
    Email     string    `json:"email"`
    Password  string    `json:"-"`                    // Ignored in JSON
    CreatedAt time.Time `json:"created_at"`           // Custom JSON key
    UpdatedAt time.Time `json:"updated_at,omitempty"` // Omit if zero value
}

// Address - separate struct for nesting
type Address struct {
    Street  string
    City    string
    Country string
}

// Customer with nested (not embedded) Address
type Customer struct {
    Name    string
    Email   string
    Address Address  // Named field - NOT promoted
}

// Company with pointer field
type Company struct {
    Name string
    CEO  *Person  // Pointer to Person - can be nil
}