package main

import (
    "fmt"
    "math"
)

func main() {
    // ============================================
    // METHODS - FUNCTIONS WITH RECEIVERS
    // ============================================
    // Methods are functions attached to types
    // Like Java/C++ methods but without classes
    // Unlike Python: receiver is explicit, not "self"
    
    // ============================================
    // VALUE RECEIVER
    // ============================================
    // Gets a COPY of the value
    // Cannot modify original
    
    fmt.Println("=== Value receiver ===")
    
    rect := Rectangle{Width: 10, Height: 5}
    
    area := rect.Area()  // Method call with . operator
    fmt.Println("Area:", area)  // 50
    
    perimeter := rect.Perimeter()
    fmt.Println("Perimeter:", perimeter)  // 30
    
    // ============================================
    // POINTER RECEIVER
    // ============================================
    // Gets a POINTER to the value
    // CAN modify original
    
    fmt.Println("\n=== Pointer receiver ===")
    
    circle := Circle{Radius: 5}
    
    // Method with pointer receiver
    circle.Scale(2)  // Go automatically takes address
    fmt.Printf("After Scale(2): Radius=%.2f, Area=%.2f\n", 
        circle.Radius, circle.Area())
    
    // ============================================
    // GO AUTOMATICALLY HANDLES ADDRESSING
    // ============================================
    // If method has pointer receiver, Go takes address automatically
    // If method has value receiver, Go dereferences automatically
    
    fmt.Println("\n=== Automatic addressing ===")
    
    r := Rectangle{Width: 10, Height: 5}
    
    // Value receiver - works on value
    fmt.Println("Area (value):", r.Area())
    
    // Value receiver - works on pointer (auto-dereference)
    rPtr := &r
    fmt.Println("Area (pointer):", rPtr.Area())
    
    // Pointer receiver - works on pointer
    c := Circle{Radius: 5}
    cPtr := &c
    cPtr.Scale(2)  // OK - pointer to pointer receiver
    
    // Pointer receiver - works on value (auto-address)
    c.Scale(2)  // OK - Go automatically does &c
    
    // ============================================
    // WHEN TO USE VALUE VS POINTER RECEIVER
    // ============================================
    // Value receiver when:
    // - Method doesn't need to modify receiver
    // - Receiver is small (copy is cheap)
    // - Want immutability semantics
    
    // Pointer receiver when:
    // - Method needs to modify receiver
    // - Receiver is large (avoid copying)
    // - Consistency (if one method needs pointer, use for all)
    
    // ============================================
    // METHODS ON NON-STRUCT TYPES
    // ============================================
    // Unlike Java/C++, methods can be on ANY type (not just structs/classes)
    // But NOT on built-in types or types from other packages
    
    fmt.Println("\n=== Method on custom type ===")
    
    myInt := MyInt(100)
    fmt.Println("Double:", myInt.Double())   // 200
    fmt.Println("IsPositive:", myInt.IsPositive())  // true
    
    // Cannot do this:
    // func (i int) Double() int { ... }  // ERROR: int is built-in type
    // Must create named type first (like MyInt)
    
    // ============================================
    // METHOD CHAINING
    // ============================================
    // Return *Type to enable chaining
    // Like JavaScript's jQuery or Java's StringBuilder
    
    fmt.Println("\n=== Method chaining ===")
    
    builder := &StringBuilder{}
    result := builder.
        Add("Hello").
        Add(" ").
        Add("World").
        Add("!").
        Build()
    fmt.Println(result)  // "Hello World!"
    
    // ============================================
    // METHODS WITH EMBEDDED TYPES
    // ============================================
    // Methods of embedded type are promoted
    
    fmt.Println("\n=== Methods with embedding ===")
    
    emp := EmployeeWithMethods{
        PersonWithMethods: PersonWithMethods{Name: "Alice", Age: 25},
        Title:             "Developer",
    }
    
    // Promoted method from PersonWithMethods
    emp.Greet()  // Works! Calls PersonWithMethods.Greet()
    
    // Can also call explicitly
    emp.PersonWithMethods.Greet()
    
    // Method on EmployeeWithMethods
    emp.Work()
    
    // ============================================
    // METHOD VALUE AND METHOD EXPRESSION
    // ============================================
    
    fmt.Println("\n=== Method values ===")
    
    // Method value - bound to specific receiver
    rect2 := Rectangle{Width: 3, Height: 4}
    areaFunc := rect2.Area  // Method value
    fmt.Println("Method value:", areaFunc())  // 12
    
    // Method expression - receiver as first argument
    areaExpr := Rectangle.Area  // Method expression
    fmt.Println("Method expression:", areaExpr(rect2))  // 12
    
    // ============================================
    // COMPARISON WITH OTHER LANGUAGES
    // ============================================
    /*
    Java:
      class Rectangle {
          double width, height;
          double area() { return width * height; }
          // 'this' is implicit receiver
      }
    
    Python:
      class Rectangle:
          def __init__(self, width, height):
              self.width = width
              self.height = height
          def area(self):  # 'self' is explicit receiver
              return self.width * self.height
    
    Go:
      type Rectangle struct { Width, Height float64 }
      func (r Rectangle) Area() float64 {  # Receiver in special position
          return r.Width * r.Height
      }
      
    Key differences:
      - Go has no "this" or "self" - receiver has a name (r)
      - Receiver is declared in function signature
      - Methods are defined outside the struct
      - No inheritance - use embedding instead
    */
}

// ============================================
// STRUCT AND METHOD DEFINITIONS
// ============================================

type Rectangle struct {
    Width, Height float64
}

// Value receiver - gets copy, cannot modify original
// (r Rectangle) is the receiver declaration
func (r Rectangle) Area() float64 {
    return r.Width * r.Height
}

// Another value receiver
func (r Rectangle) Perimeter() float64 {
    return 2 * (r.Width + r.Height)
}

type Circle struct {
    Radius float64
}

// Value receiver for Circle
func (c Circle) Area() float64 {
    return math.Pi * c.Radius * c.Radius
}

// Pointer receiver - can modify original
func (c *Circle) Scale(factor float64) {
    c.Radius *= factor  // Modifies original
}

// Custom type (not struct) for method demonstration
type MyInt int

// Method on custom type
func (m MyInt) Double() MyInt {
    return m * 2
}

// Another method on custom type
func (m MyInt) IsPositive() bool {
    return m > 0
}

// StringBuilder for method chaining example
type StringBuilder struct {
    data []byte
}

// Pointer receiver returning *StringBuilder enables chaining
func (sb *StringBuilder) Add(s string) *StringBuilder {
    sb.data = append(sb.data, s...)
    return sb  // Return self for chaining
}

func (sb *StringBuilder) Build() string {
    return string(sb.data)
}

// PersonWithMethods has a method
type PersonWithMethods struct {
    Name string
    Age  int
}

func (p PersonWithMethods) Greet() {
    fmt.Printf("Hello, I'm %s\n", p.Name)
}

// EmployeeWithMethods embeds PersonWithMethods
type EmployeeWithMethods struct {
    PersonWithMethods  // Embedded - methods promoted
    Title             string
}

func (e EmployeeWithMethods) Work() {
    fmt.Printf("%s is working as %s\n", e.Name, e.Title)
}