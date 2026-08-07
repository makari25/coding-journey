package main

import (
    "fmt"
    "math"
)

func main() {
    // ============================================
    // INTERFACES - BEHAVIOR CONTRACTS
    // ============================================
    // Go interfaces are IMPLICIT - types don't declare they implement
    // Unlike Java: class MyClass implements MyInterface { }
    // Unlike Python: No formal interface (use duck typing or ABC)
    // Go: If a type has all methods of interface, it implements it
    
    // ============================================
    // BASIC INTERFACE
    // ============================================
    
    fmt.Println("=== Basic interface ===")
    
    var s Shape  // Interface variable
    
    // Rectangle implements Shape (has Area() method)
    s = Rectangle{Width: 10, Height: 5}
    fmt.Printf("Rectangle area: %.2f\n", s.Area())  // 50
    
    // Circle implements Shape (has Area() method)
    s = Circle{Radius: 7}
    fmt.Printf("Circle area: %.2f\n", s.Area())  // 153.94
    
    // ============================================
    // INTERFACE WITH MULTIPLE METHODS
    // ============================================
    
    fmt.Println("\n=== Multiple methods ===")
    
    var g Geometry
    g = Rectangle{Width: 3, Height: 4}
    fmt.Printf("Rectangle: Area=%.2f, Perimeter=%.2f\n", g.Area(), g.Perimeter())
    
    g = Circle{Radius: 5}
    fmt.Printf("Circle: Area=%.2f, Perimeter=%.2f\n", g.Area(), g.Perimeter())
    
    // ============================================
    // EMPTY INTERFACE (any)
    // ============================================
    // interface{} can hold ANY value
    // Like Java's Object, Python's any type
    // In Go 1.18+: can use 'any' as alias
    
    fmt.Println("\n=== Empty interface (any) ===")
    
    var anything interface{}
    // Or in Go 1.18+: var anything any
    
    anything = 42
    fmt.Println("Int:", anything)
    
    anything = "hello"
    fmt.Println("String:", anything)
    
    anything = []int{1, 2, 3}
    fmt.Println("Slice:", anything)
    
    anything = Rectangle{Width: 5, Height: 3}
    fmt.Println("Struct:", anything)
    
    // ============================================
    // TYPE ASSERTION
    // ============================================
    // Extract concrete type from interface
    // Like Java's casting but safer
    
    fmt.Println("\n=== Type assertion ===")
    
    var i interface{} = "hello"
    
    // Safe assertion with "comma ok" idiom
    if str, ok := i.(string); ok {
        fmt.Println("It's a string:", str)
    }
    
    if num, ok := i.(int); ok {
        fmt.Println("It's an int:", num)
    } else {
        fmt.Println("Not an int")
    }
    
    // Unsafe assertion - panics if wrong type
    // str := i.(string)  // OK
    // num := i.(int)     // PANIC!
    
    // ============================================
    // TYPE SWITCH
    // ============================================
    // Clean way to handle multiple possible types
    
    fmt.Println("\n=== Type switch ===")
    
    checkType(42)
    checkType("hello")
    checkType(3.14)
    checkType(true)
    checkType([]int{1, 2, 3})
    
    // ============================================
    // INTERFACE COMPOSITION
    // ============================================
    // Interfaces can embed other interfaces
    // Like Java's interface extending interface
    
    fmt.Println("\n=== Interface composition ===")
    
    var rw ReadWriter = &MyReadWriteBuffer{}
    rw.Read()
    rw.Write("data")
    
    // ============================================
    // NIL INTERFACE vs INTERFACE WITH NIL VALUE
    // ============================================
    // Important distinction!
    
    fmt.Println("\n=== Nil interface nuances ===")
    
    // Nil interface
    var nilInterface Shape
    fmt.Println("Nil interface:", nilInterface == nil)  // true
    
    // Interface with nil underlying value
    var rectPtr *Rectangle
    var shapeInterface Shape = rectPtr  // Interface holds nil pointer
    fmt.Println("Interface with nil value:", shapeInterface == nil)  // false!
    // Even though rectPtr is nil, the interface is not nil
    // Because interface has (type, value) and type is *Rectangle
    
    // This would panic if we call shapeInterface.Area()
    // Because it tries to call method on nil pointer
    
    // ============================================
    // USING INTERFACES FOR POLYMORPHISM
    // ============================================
    
    fmt.Println("\n=== Polymorphism ===")
    
    shapes := []Shape{
        Rectangle{Width: 10, Height: 5},
        Circle{Radius: 7},
        Rectangle{Width: 3, Height: 3},
        Circle{Radius: 2},
    }
    
    totalArea := 0.0
    for _, shape := range shapes {
        totalArea += shape.Area()
    }
    fmt.Printf("Total area: %.2f\n", totalArea)
    
    // ============================================
    // COMMON INTERFACE PATTERNS
    // ============================================
    
    // Stringer interface (from fmt package)
    // type Stringer interface { String() string }
    // If type has String() method, fmt.Print uses it
    
    fmt.Println("\n=== Stringer interface ===")
    
    p := PersonWithName{FirstName: "John", LastName: "Doe"}
    fmt.Println(p)  // Calls p.String() automatically
    
    // ============================================
    // COMPARISON WITH OTHER LANGUAGES
    // ============================================
    /*
    Java (Explicit):
      interface Shape {
          double area();
      }
      class Rectangle implements Shape {
          public double area() { ... }
      }
    
    Python (Duck typing):
      class Rectangle:
          def area(self): ...
      # No formal interface, just use any object with area()
    
    Go (Implicit):
      type Shape interface {
          Area() float64
      }
      type Rectangle struct { ... }
      func (r Rectangle) Area() float64 { ... }
      // Rectangle automatically implements Shape
      
    Advantages of Go's approach:
      - No boilerplate "implements" declaration
      - Can implement interfaces from other packages
      - Decouples definition from implementation
    */
}

// ============================================
// INTERFACE DEFINITIONS
// ============================================

// Shape interface - one method
type Shape interface {
    Area() float64
}

// Geometry interface - multiple methods
type Geometry interface {
    Area() float64
    Perimeter() float64
}

// Read interface
type Read interface {
    Read()
}

// Write interface
type Write interface {
    Write(data string)
}

// ReadWriter composes Read and Write
type ReadWriter interface {
    Read
    Write
}

// ============================================
// TYPES IMPLEMENTING INTERFACES
// ============================================

// Rectangle already has Area() and Perimeter() methods (from 14_methods.go)
// It automatically implements Shape and Geometry

// Circle already has Area() method
// It needs Perimeter() to implement Geometry
func (c Circle) Perimeter() float64 {
    return 2 * math.Pi * c.Radius
}

// MyReadWriteBuffer implements ReadWriter
type MyReadWriteBuffer struct {
    data []byte
}

func (b *MyReadWriteBuffer) Read() {
    fmt.Println("Reading from buffer")
}

func (b *MyReadWriteBuffer) Write(data string) {
    b.data = append(b.data, data...)
    fmt.Println("Writing to buffer:", data)
}

// PersonWithName implements Stringer interface
type PersonWithName struct {
    FirstName, LastName string
}

// String() makes PersonWithName implement fmt.Stringer
func (p PersonWithName) String() string {
    return p.FirstName + " " + p.LastName
}

// Helper function for type switch demonstration
func checkType(i interface{}) {
    switch v := i.(type) {
    case int:
        fmt.Printf("Integer: %d\n", v)
    case string:
        fmt.Printf("String: %s\n", v)
    case float64:
        fmt.Printf("Float: %f\n", v)
    case bool:
        fmt.Printf("Boolean: %t\n", v)
    default:
        fmt.Printf("Unknown type: %T\n", v)
    }
}