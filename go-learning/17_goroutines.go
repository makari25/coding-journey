package main

import (
    "fmt"
    "runtime"
    "sync"
    "time"
)

func main() {
    // ============================================
    // GOROUTINES - LIGHTWEIGHT THREADS
    // ============================================
    // Goroutines are Go's way of doing concurrency
    // Unlike OS threads: much lighter (2KB vs 1MB stack)
    // Unlike Python's threading: no GIL, true parallelism
    // Unlike JavaScript: no single-threaded limitation
    
    // ============================================
    // STARTING A GOROUTINE
    // ============================================
    // Just add 'go' before function call
    
    fmt.Println("=== Basic goroutine ===")
    fmt.Println("Main: Before goroutine")
    
    go sayHello()  // Launch goroutine
    
    fmt.Println("Main: After goroutine")
    
    // Small sleep to let goroutine run
    // (In real code, use WaitGroup, not sleep!)
    time.Sleep(100 * time.Millisecond)
    
    // ============================================
    // ANONYMOUS GOROUTINE
    // ============================================
    
    fmt.Println("\n=== Anonymous goroutine ===")
    
    go func() {
        fmt.Println("Hello from anonymous goroutine!")
    }()
    
    time.Sleep(100 * time.Millisecond)
    
    // ============================================
    // WAITGROUP - PROPER SYNCHRONIZATION
    // ============================================
    // Don't use time.Sleep to wait for goroutines!
    // Use sync.WaitGroup
    
    fmt.Println("\n=== WaitGroup ===")
    
    var wg sync.WaitGroup
    
    for i := 0; i < 5; i++ {
        wg.Add(1)  // Increment counter before launching
        go func(id int) {
            defer wg.Done()  // Decrement when done
            fmt.Printf("Worker %d starting\n", id)
            time.Sleep(50 * time.Millisecond)
            fmt.Printf("Worker %d done\n", id)
        }(i)  // Pass i as argument! (important - see closure gotcha)
    }
    
    wg.Wait()  // Block until counter is 0
    fmt.Println("All workers done")
    
    // ============================================
    // CLOSURE VARIABLE CAPTURE GOTCHA
    // ============================================
    // Classic Go mistake - all goroutines share same variable
    
    fmt.Println("\n=== Closure gotcha ===")
    
    // WRONG - all goroutines see same i
    var wg2 sync.WaitGroup
    for i := 0; i < 3; i++ {
        wg2.Add(1)
        go func() {
            defer wg2.Done()
            fmt.Println("Wrong:", i)  // Might print 3, 3, 3
        }()
    }
    wg2.Wait()
    
    // CORRECT - pass i as argument
    var wg3 sync.WaitGroup
    for i := 0; i < 3; i++ {
        wg3.Add(1)
        go func(id int) {
            defer wg3.Done()
            fmt.Println("Correct:", id)  // Prints 0, 1, 2
        }(i)
    }
    wg3.Wait()
    
    // ============================================
    // HOW MANY GOROUTINES?
    // ============================================
    // Goroutines are so lightweight you can have millions!
    
    fmt.Println("\n=== Many goroutines ===")
    
    start := time.Now()
    var wg4 sync.WaitGroup
    
    for i := 0; i < 10000; i++ {
        wg4.Add(1)
        go func(id int) {
            defer wg4.Done()
            // Do minimal work
            _ = id
        }(i)
    }
    
    wg4.Wait()
    fmt.Printf("Launched 10000 goroutines in %v\n", time.Since(start))
    
    // ============================================
    // GOMAXPROCS
    // ============================================
    // Number of OS threads that can execute goroutines simultaneously
    
    fmt.Println("\n=== GOMAXPROCS ===")
    fmt.Println("GOMAXPROCS:", runtime.GOMAXPROCS(0))  // 0 = read current
    // Default is number of CPU cores
    // Before Go 1.5: default was 1 (no parallelism, only concurrency)
    
    // ============================================
    // GOROUTINE SCHEDULING
    // ============================================
    // Go uses M:N scheduling (M goroutines on N OS threads)
    // Cooperative scheduling - goroutines yield at function calls
    // No preemption at arbitrary points (changing in newer Go versions)
    
    fmt.Println("\n=== Scheduling demo ===")
    
    var wg5 sync.WaitGroup
    wg5.Add(2)
    
    go func() {
        defer wg5.Done()
        for i := 0; i < 5; i++ {
            fmt.Println("Goroutine A:", i)
            runtime.Gosched()  // Hint to scheduler (usually not needed)
        }
    }()
    
    go func() {
        defer wg5.Done()
        for i := 0; i < 5; i++ {
            fmt.Println("Goroutine B:", i)
            runtime.Gosched()
        }
    }()
    
    wg5.Wait()
    
    // ============================================
    // COMPARISON WITH OTHER LANGUAGES
    // ============================================
    /*
    Java Threads:
      Thread t = new Thread(() -> {
          System.out.println("Hello");
      });
      t.start();
      // OS thread - heavy (~1MB stack)
    
    Python Threading:
      import threading
      t = threading.Thread(target=say_hello)
      t.start()
      # Limited by GIL - no true parallelism for CPU work
    
    JavaScript:
      // No threads (single-threaded)
      // Use Web Workers for parallelism
      // Use async/await for concurrency
    
    Go Goroutines:
      go sayHello()
      // Lightweight (~2KB stack, grows as needed)
      // Multiplexed onto OS threads
      // True parallelism available
    */
}

func sayHello() {
    fmt.Println("Hello from goroutine!")
}