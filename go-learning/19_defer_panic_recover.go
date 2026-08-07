package main

import (
    "fmt"
)

func main() {
    // ============================================
    // DEFER
    // ============================================
    // Schedules function call to run when enclosing function returns
    // Like Java's finally, Python's context manager exit
    // But more flexible - can have multiple defers
    
    fmt.Println("=== Basic defer ===")
    deferExample()
    
    // ============================================
    // DEFER EXECUTION ORDER (LIFO)
    // ============================================
    
    fmt.Println("\n=== Defer order (LIFO) ===")
    deferOrder()
    
    // ============================================
    // DEFER WITH ARGUMENTS
    // ============================================
    // Arguments are evaluated WHEN DEFER IS CALLED, not when executed
    
    fmt.Println("\n=== Defer argument evaluation ===")
    deferArguments()
    
    // ============================================
    // COMMON DEFER PATTERNS
    // ============================================
    
    fmt.Println("\n=== Common defer patterns ===")
    
    // Pattern 1: Close resources
    deferCloseExample()
    
    // Pattern 2: Unlock mutex
    deferUnlockExample()
    
    // Pattern 3: Recover from panic
    deferRecoverExample()
    
    // ============================================
    // PANIC
    // ============================================
    // Runtime error that stops normal execution
    // Like exceptions in other languages but shouldn't be used for normal errors
    
    fmt.Println("\n=== Panic ===")
    
    // Uncomment to see panic:
    // panicExample()  // This would crash the program
    
    // Controlled panic with recover
    safePanicExample()
    
    // ============================================
    // RECOVER
    // ============================================
    // Stops a panic and returns the panic value
    // MUST be called inside a deferred function
    // Like try-catch but only in deferred functions
    
    fmt.Println("\n=== Recover ===")
    
    result := safeDivide(10, 0)
    if result == "" {
        fmt.Println("Recovered from panic")
    }
    
    result = safeDivide(10, 2)
    fmt.Println("Result:", result)
    
    // ============================================
    // WHEN TO USE PANIC/RECOVER
    // ============================================
    /*
    USE panic for:
    - Unrecoverable programming errors
    - Initialization failures that should never happen
    - Programmer errors (not user errors)
    
    Example: 
      - Accessing slice out of bounds
      - Nil pointer dereference
      - Invalid state that "can't happen"
    
    DON'T USE panic for:
    - User input errors (use error return)
    - File not found (use error return)
    - Network errors (use error return)
    - Any error that's expected to occur
    
    USE recover for:
    - Preventing crashes in library code
    - Cleaning up after unexpected panics
    - Server code that shouldn't crash
    */
}

// ============================================
// DEFER EXAMPLES
// ============================================

func deferExample() {
    defer fmt.Println("1 - Deferred")  // Runs last
    fmt.Println("2 - Normal")
    fmt.Println("3 - Normal")
    // Output: 2, 3, 1
}

func deferOrder() {
    defer fmt.Println("First defer")   // Runs 3rd
    defer fmt.Println("Second defer")  // Runs 2nd
    defer fmt.Println("Third defer")   // Runs 1st
    fmt.Println("Normal execution")
    // Output: Normal, Third, Second, First
}

func deferArguments() {
    i := 0
    defer fmt.Println("Deferred i:", i)  // i is 0 when defer is CALLED
    i = 100
    fmt.Println("Current i:", i)
    // Output: Current i: 100, Deferred i: 0
}

// Simulated file close (would use os.File in real code)
type FakeFile struct {
    Name string
    Open bool
}

func (f *FakeFile) Close() {
    f.Open = false
    fmt.Println("Closed file:", f.Name)
}

func deferCloseExample() {
    file := &FakeFile{Name: "test.txt", Open: true}
    defer file.Close()  // Guaranteed to close, even if error occurs
    
    fmt.Println("Working with file...")
    // Do file operations...
}

// Simulated mutex
type FakeMutex struct {
    Locked bool
}

func (m *FakeMutex) Lock()   { m.Locked = true; fmt.Println("Locked") }
func (m *FakeMutex) Unlock() { m.Locked = false; fmt.Println("Unlocked") }

func deferUnlockExample() {
    mu := &FakeMutex{}
    mu.Lock()
    defer mu.Unlock()  // Guaranteed to unlock
    
    fmt.Println("Critical section...")
    // Do protected work...
}

// ============================================
// PANIC EXAMPLES
// ============================================

func panicExample() {
    fmt.Println("About to panic")
    panic("something terrible happened!")
    fmt.Println("This never prints")  // Unreachable
}

func safePanicExample() {
    defer func() {
        if r := recover(); r != nil {
            fmt.Println("Recovered from panic:", r)
        }
    }()
    
    fmt.Println("About to panic safely")
    panic("controlled panic!")
    fmt.Println("This never prints")
}

func safeDivide(a, b int) string {
    // Defer recover to catch any panic
    defer func() {
        if r := recover(); r != nil {
            fmt.Println("Recovered in safeDivide:", r)
        }
    }()
    
    if b == 0 {
        panic("division by zero!")
    }
    
    return fmt.Sprintf("%d", a/b)
}

func deferRecoverExample() {
    defer func() {
        if r := recover(); r != nil {
            fmt.Println("Recovered:", r)
        }
    }()
    
    fmt.Println("About to panic...")
    panic("example panic!")
}