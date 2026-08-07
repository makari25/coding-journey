package main

import (
    "errors"
    "fmt"
    "os"
    "strings"
)

func main() {
    // ============================================
    // ERROR HANDLING IN GO
    // ============================================
    // Go doesn't have exceptions (try/catch/finally)
    // Errors are VALUES returned from functions
    // This makes control flow explicit and predictable
    
    // ============================================
    // BASIC ERROR PATTERN
    // ============================================
    
    fmt.Println("=== Basic error pattern ===")
    
    result, err := divide(10, 2)
    if err != nil {
        fmt.Println("Error:", err)
    } else {
        fmt.Println("Result:", result)
    }
    
    result, err = divide(10, 0)
    if err != nil {
        fmt.Println("Error:", err)  // This prints
    } else {
        fmt.Println("Result:", result)
    }
    
    // ============================================
    // CREATING ERRORS
    // ============================================
    
    fmt.Println("\n=== Creating errors ===")
    
    // errors.New - simple error with message
    err1 := errors.New("something went wrong")
    fmt.Println("errors.New:", err1)
    
    // fmt.Errorf - formatted error message
    err2 := fmt.Errorf("invalid value: %d", 42)
    fmt.Println("fmt.Errorf:", err2)
    
    // fmt.Errorf with %w - wraps another error (Go 1.13+)
    // Enables error unwrapping
    baseErr := errors.New("base error")
    wrappedErr := fmt.Errorf("operation failed: %w", baseErr)
    fmt.Println("Wrapped:", wrappedErr)
    
    // ============================================
    // ERROR WRAPPING AND UNWRAPPING
    // ============================================
    
    fmt.Println("\n=== Error wrapping ===")
    
    // errors.Is - checks if error matches a specific error
    // Replaces direct comparison (err == target)
    if errors.Is(wrappedErr, baseErr) {
        fmt.Println("wrappedErr contains baseErr")
    }
    
    // errors.As - extracts specific error type
    // Useful for custom error types
    result, err = detailedDivide(10, 0)
    if err != nil {
        var divErr *DivisionError
        if errors.As(err, &divErr) {
            fmt.Printf("Division error: dividend=%d, divisor=%d\n", 
                divErr.Dividend, divErr.Divisor)
        }
    }
    
    // ============================================
    // CUSTOM ERROR TYPES
    // ============================================
    
    fmt.Println("\n=== Custom error types ===")
    
    err = validateAge(150)
    if err != nil {
        // Type assertion to get custom error
        if ageErr, ok := err.(*AgeError); ok {
            fmt.Printf("AgeError: %s (age: %d)\n", ageErr.Message, ageErr.Age)
        }
    }
    
    // ============================================
    // SENTINEL ERRORS
    // ============================================
    // Predefined error values that can be compared
    
    fmt.Println("\n=== Sentinel errors ===")
    
    err = readFile("nonexistent.txt")
    if errors.Is(err, ErrNotFound) {
        fmt.Println("File not found")
    } else if err != nil {
        fmt.Println("Other error:", err)
    }
    
    // ============================================
    // DEFER FOR CLEANUP
    // ============================================
    // Common pattern: open resource, defer close, then use
    
    fmt.Println("\n=== Defer for cleanup ===")
    
    err = processFile("example.txt")
    if err != nil {
        fmt.Println("Error:", err)
    }
    
    // ============================================
    // ERROR HANDLING PATTERNS
    // ============================================
    
    fmt.Println("\n=== Error handling patterns ===")
    
    // Pattern 1: Early return on error
    // This is the most common Go pattern
    err = multiStepOperation()
    if err != nil {
        fmt.Println("Multi-step failed:", err)
        return  // Exit early
    }
    fmt.Println("Multi-step succeeded")
    
    // Pattern 2: Accumulate errors
    errs := validateUser(User{
        Name:  "",
        Email: "invalid-email",
        Age:   -5,
    })
    if len(errs) > 0 {
        fmt.Println("Validation errors:")
        for _, e := range errs {
            fmt.Println(" -", e)
        }
    }
    
    // ============================================
    // COMPARISON WITH OTHER LANGUAGES
    // ============================================
    /*
    Java (Exceptions):
      try {
          int result = divide(10, 0);
      } catch (ArithmeticException e) {
          System.out.println(e.getMessage());
      } finally {
          // Cleanup
      }
    
    Python (Exceptions):
      try:
          result = divide(10, 0)
      except ValueError as e:
          print(e)
      finally:
          # Cleanup
    
    Go (Error values):
      result, err := divide(10, 0)
      if err != nil {
          fmt.Println(err)
          return
      }
      // Success path continues here
      
    Pros of Go approach:
      - Control flow is explicit (no hidden jumps)
      - Easy to see which functions can fail
      - Errors are just values, easy to handle
      
    Cons:
      - Verbose for simple error propagation
      - Easy to forget to check errors
    */
}

// ============================================
// ERROR DEFINITIONS AND FUNCTIONS
// ============================================

// Sentinel errors - predefined values for specific cases
// Like HTTP status codes but for errors
var (
    ErrNotFound    = errors.New("not found")
    ErrPermission  = errors.New("permission denied")
    ErrInvalidInput = errors.New("invalid input")
)

// Simple error return
func divide(a, b int) (int, error) {
    if b == 0 {
        return 0, errors.New("division by zero")
    }
    return a / b, nil
}

// Custom error type - implements error interface
type DivisionError struct {
    Dividend int
    Divisor  int
}

// Error() makes DivisionError implement error interface
func (e *DivisionError) Error() string {
    return fmt.Sprintf("cannot divide %d by %d", e.Dividend, e.Divisor)
}

func detailedDivide(a, b int) (int, error) {
    if b == 0 {
        return 0, &DivisionError{Dividend: a, Divisor: b}
    }
    return a / b, nil
}

// Another custom error type
type AgeError struct {
    Age     int
    Message string
}

func (e *AgeError) Error() string {
    return e.Message
}

func validateAge(age int) error {
    if age < 0 {
        return &AgeError{Age: age, Message: "age cannot be negative"}
    }
    if age > 150 {
        return &AgeError{Age: age, Message: "age seems unrealistic"}
    }
    return nil
}

// Function returning sentinel error
func readFile(filename string) error {
    // In real code, use os.Open
    return ErrNotFound
}

// Defer pattern example
func processFile(filename string) error {
    // In real code:
    // file, err := os.Open(filename)
    // if err != nil {
    //     return err
    // }
    // defer file.Close()  // Guaranteed to run
    
    // Simulated for demonstration
    fmt.Println("File opened (simulated)")
    defer fmt.Println("File closed (deferred)")
    
    // Process file...
    fmt.Println("Processing file...")
    
    return nil
}

// Early return pattern
func multiStepOperation() error {
    // Step 1
    if err := step1(); err != nil {
        return fmt.Errorf("step 1 failed: %w", err)
    }
    
    // Step 2
    if err := step2(); err != nil {
        return fmt.Errorf("step 2 failed: %w", err)
    }
    
    // Step 3
    if err := step3(); err != nil {
        return fmt.Errorf("step 3 failed: %w", err)
    }
    
    return nil
}

func step1() error  { return nil }
func step2() error  { return nil }
func step3() error  { return nil }

// Accumulate multiple errors
type User struct {
    Name  string
    Email string
    Age   int
}

func validateUser(u User) []error {
    var errs []error
    
    if u.Name == "" {
        errs = append(errs, errors.New("name is required"))
    }
    
    if !strings.Contains(u.Email, "@") {
        errs = append(errs, errors.New("invalid email format"))
    }
    
    if u.Age < 0 || u.Age > 150 {
        errs = append(errs, errors.New("invalid age"))
    }
    
    return errs
}

// Demonstrate error variables being checked
var _ = os.ErrNotExist  // Reference to show standard library errors exist