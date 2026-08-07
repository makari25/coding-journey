package main

import (
    "fmt"
    "time"
)

func main() {
    // ============================================
    // BASIC SWITCH
    // ============================================
    // Unlike C/Java: No break needed! Go breaks automatically
    // This prevents the common "fall-through bug" in other languages
    
    day := "Monday"
    
    switch day {
    case "Monday":
        fmt.Println("Start of work week")
        // No break needed - Go breaks automatically
    case "Tuesday":
        fmt.Println("Day 2")
    case "Wednesday":
        fmt.Println("Midweek")
    case "Thursday":
        fmt.Println("Day 4")
    case "Friday":
        fmt.Println("TGIF!")
    case "Saturday", "Sunday":  // Multiple values in one case
        fmt.Println("Weekend!")
    default:
        fmt.Println("Unknown day")
    }
    
    // ============================================
    // SWITCH WITH FALLTHROUGH
    // ============================================
    // If you WANT fallthrough (rare), use fallthrough keyword explicitly
    
    num := 1
    switch num {
    case 1:
        fmt.Println("One")
        fallthrough  // Explicitly request fallthrough
    case 2:
        fmt.Println("Two")  // This also executes!
        fallthrough
    case 3:
        fmt.Println("Three")  // This also executes!
    default:
        fmt.Println("Default")
    }
    // Output: One, Two, Three
    
    // ============================================
    // SWITCH WITHOUT CONDITION (Like if-else chain)
    // ============================================
    // This is a Go idiom for cleaner if-else-if chains
    
    hour := time.Now().Hour()
    
    switch {
    case hour < 12:
        fmt.Println("Good morning!")
    case hour < 17:
        fmt.Println("Good afternoon!")
    case hour < 21:
        fmt.Println("Good evening!")
    default:
        fmt.Println("Good night!")
    }
    
    // Compare to if-else:
    // if hour < 12 {
    //     fmt.Println("Good morning!")
    // } else if hour < 17 {
    //     fmt.Println("Good afternoon!")
    // } else if hour < 21 {
    //     fmt.Println("Good evening!")
    // } else {
    //     fmt.Println("Good night!")
    // }
    
    // ============================================
    // SWITCH WITH INITIALIZATION
    // ============================================
    // Like if, switch can have initialization statement
    
    switch today := time.Now().Weekday(); today {
    case time.Saturday, time.Sunday:
        fmt.Println("It's the weekend!")
    default:
        fmt.Println("It's a weekday")
    }
    
    // ============================================
    // TYPE SWITCH (Unique Feature!)
    // ============================================
    // Switch on the TYPE of an interface value
    // This is like Java's instanceof checks but more elegant
    // Used heavily in Go for interface handling
    
    var i interface{} = "hello"  // empty interface can hold any type
    
    switch v := i.(type) {  // type assertion with switch
    case int:
        fmt.Printf("Integer: %d\n", v)
    case string:
        fmt.Printf("String: %s\n", v)  // This matches
    case float64:
        fmt.Printf("Float: %f\n", v)
    case bool:
        fmt.Printf("Boolean: %t\n", v)
    default:
        fmt.Printf("Unknown type: %T\n", v)
    }
    
}