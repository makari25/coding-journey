package main

import (
    "errors"
    "fmt"
    "strings"
    "testing"
)

// ============================================
// TESTING IN GO
// ============================================
// Go has built-in testing (no external framework needed)
// Test files must end with _test.go
// Test functions must start with Test
// Signature: func TestXxx(t *testing.T)

// ============================================
// BASIC TESTS
// ============================================

func TestAdd(t *testing.T) {
    // Arrange
    a, b := 5, 3
    expected := 8
    
    // Act
    result := add(a, b)
    
    // Assert
    if result != expected {
        // t.Errorf reports test failure but continues
        t.Errorf("add(%d, %d) = %d; want %d", a, b, result, expected)
    }
}

func TestAddNegative(t *testing.T) {
    result := add(-5, -3)
    expected := -8
    
    if result != expected {
        t.Errorf("add(-5, -3) = %d; want %d", result, expected)
    }
}

// ============================================
// TABLE-DRIVEN TESTS (Go Idiom!)
// ============================================
// Instead of writing many similar test functions,
// use a table of test cases

func TestAddTableDriven(t *testing.T) {
    tests := []struct {
        name     string
        a, b     int
        expected int
    }{
        {"positive numbers", 5, 3, 8},
        {"negative numbers", -5, -3, -8},
        {"mixed signs", 5, -3, 2},
        {"zeros", 0, 0, 0},
        {"large numbers", 1000000, 2000000, 3000000},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := add(tt.a, tt.b)
            if result != tt.expected {
                t.Errorf("got %d, want %d", result, tt.expected)
            }
        })
    }
}

// ============================================
// TESTING ERRORS
// ============================================

func TestDivide(t *testing.T) {
    // Success case
    result, err := divide(10, 2)
    if err != nil {
        t.Errorf("unexpected error: %v", err)
    }
    if result != 5 {
        t.Errorf("divide(10, 2) = %d; want 5", result)
    }
}

func TestDivideByZero(t *testing.T) {
    // Error case - expect error
    _, err := divide(10, 0)
    if err == nil {
        t.Error("expected error for division by zero, got nil")
    }
    
    // Check error message
    expectedMsg := "division by zero"
    if !strings.Contains(err.Error(), expectedMsg) {
        t.Errorf("error message %q doesn't contain %q", err.Error(), expectedMsg)
    }
}

// ============================================
// TESTING WITH TESTIFERROR (Go 1.13+)
// ============================================

func TestDivideWithErrorsIs(t *testing.T) {
    _, err := divide(10, 0)
    
    // errors.Is checks if error matches (including wrapped errors)
    if !errors.Is(err, errors.New("division by zero")) {
        t.Errorf("expected division by zero error")
    }
}

// ============================================
// SUBTESTS
// ============================================

func TestStringOperations(t *testing.T) {
    t.Run("ToUpper", func(t *testing.T) {
        result := strings.ToUpper("hello")
        if result != "HELLO" {
            t.Errorf("ToUpper(hello) = %s; want HELLO", result)
        }
    })
    
    t.Run("ToLower", func(t *testing.T) {
        result := strings.ToLower("HELLO")
        if result != "hello" {
            t.Errorf("ToLower(HELLO) = %s; want hello", result)
        }
    })
    
    t.Run("Contains", func(t *testing.T) {
        if !strings.Contains("hello", "ell") {
            t.Error("Contains(hello, ell) = false; want true")
        }
    })
}

// ============================================
// SETUP AND TEARDOWN
// ============================================

func TestWithSetup(t *testing.T) {
    // Setup
    setup := "initialized"
    defer func() {
        // Teardown
        setup = ""
        fmt.Println("Teardown complete")
    }()
    
    // Test
    if setup != "initialized" {
        t.Error("setup failed")
    }
    
    t.Log("Test ran with setup:", setup)
}

// ============================================
// BENCHMARKS
// ============================================
// Benchmark functions start with Benchmark
// Signature: func BenchmarkXxx(b *testing.B)

func BenchmarkAdd(b *testing.B) {
    for i := 0; i < b.N; i++ {
        add(5, 3)
    }
}

func BenchmarkStringConcat(b *testing.B) {
    for i := 0; i < b.N; i++ {
        _ = "hello" + " " + "world"
    }
}

func BenchmarkStringBuilder(b *testing.B) {
    for i := 0; i < b.N; i++ {
        var sb strings.Builder
        sb.WriteString("hello")
        sb.WriteString(" ")
        sb.WriteString("world")
        _ = sb.String()
    }
}

// ============================================
// EXAMPLE TESTS
// ============================================
// Example functions demonstrate usage and verify output
// Output must match exactly (including formatting)

func ExampleAdd() {
    sum := add(2, 3)
    fmt.Println(sum)
    // Output: 5
}

// ============================================
// HELPER FUNCTIONS FOR TESTING
// ============================================

// assertEqual - reduces boilerplate in tests
func assertEqual(t *testing.T, expected, actual interface{}, msg string) {
    t.Helper()  // Marks this as test helper (errors point to caller)
    
    if expected != actual {
        t.Errorf("%s: expected %v, got %v", msg, expected, actual)
    }
}

func TestWithHelper(t *testing.T) {
    assertEqual(t, 8, add(5, 3), "add(5,3)")
    assertEqual(t, -8, add(-5, -3), "add(-5,-3)")
}

// ============================================
// HOW TO RUN TESTS
// ============================================
/*
Run all tests in current package:
  go test

Run with verbose output:
  go test -v

Run specific test:
  go test -run TestAdd

Run tests in all subdirectories:
  go test ./...

Run benchmarks:
  go test -bench=.

Run benchmarks with memory allocation info:
  go test -bench=. -benchmem

Run with coverage:
  go test -cover

Generate coverage report:
  go test -coverprofile=coverage.out
  go tool cover -html=coverage.out

Run tests and show package list:
  go test -v ./...

Skip long-running tests:
  go test -short
*/