package main

import (
    "fmt"
    "sync"
    "time"
)

func main() {
    // ============================================
    // CHANNELS - GOROUTINE COMMUNICATION
    // ============================================
    // Channels allow goroutines to communicate safely
    // "Don't communicate by sharing memory; share memory by communicating"
    // Like pipes in Unix, message queues in other systems
    
    // ============================================
    // CREATING CHANNELS
    // ============================================
    
    fmt.Println("=== Creating channels ===")
    
    // Unbuffered channel - sender blocks until receiver reads
    unbuffered := make(chan int)
    
    // Buffered channel - can hold N values without receiver
    buffered := make(chan int, 5)
    
    fmt.Println("Unbuffered created")
    fmt.Println("Buffered (capacity 5) created")
    
    // ============================================
    // SENDING AND RECEIVING
    // ============================================
    // channel <- value  : send
    // value <- channel  : receive
    // <-channel        : receive and discard
    
    fmt.Println("\n=== Send and receive ===")
    
    ch := make(chan string)
    
    // Start goroutine that sends
    go func() {
        ch <- "Hello from goroutine!"  // Blocks until someone receives
    }()
    
    // Receive (blocks until someone sends)
    msg := <-ch
    fmt.Println("Received:", msg)
    
    // ============================================
    // BUFFERED CHANNELS
    // ============================================
    // Buffered channels don't block until full
    
    fmt.Println("\n=== Buffered channel ===")
    
    bufCh := make(chan int, 3)  // Can hold 3 values
    
    // These don't block (channel not full)
    bufCh <- 1
    bufCh <- 2
    bufCh <- 3
    
    fmt.Println("Sent 1, 2, 3 to buffered channel")
    
    // This would block (channel is full):
    // bufCh <- 4  // DEADLOCK if no receiver!
    
    // Receive
    fmt.Println("Received:", <-bufCh)  // 1
    fmt.Println("Received:", <-bufCh)  // 2
    
    // Now there's space, can send again
    bufCh <- 4
    fmt.Println("Sent 4")
    
    // Drain remaining
    fmt.Println("Received:", <-bufCh)  // 3
    fmt.Println("Received:", <-bufCh)  // 4
    
    // ============================================
    // CLOSING CHANNELS
    // ============================================
    // Close to signal no more values will be sent
    // Receivers can detect close with "comma ok" idiom
    
    fmt.Println("\n=== Closing channels ===")
    
    ch2 := make(chan int)
    
    go func() {
        for i := 0; i < 5; i++ {
            ch2 <- i
        }
        close(ch2)  // Signal: no more values
    }()
    
    // Receive until closed
    for {
        value, ok := <-ch2
        if !ok {
            fmt.Println("Channel closed")
            break
        }
        fmt.Println("Received:", value)
    }
    
    // ============================================
    // RANGE OVER CHANNEL
    // ============================================
    // Cleaner way to receive until closed
    
    fmt.Println("\n=== Range over channel ===")
    
    ch3 := make(chan int)
    
    go func() {
        for i := 10; i < 15; i++ {
            ch3 <- i
        }
        close(ch3)
    }()
    
    // Range automatically stops when channel is closed
    for value := range ch3 {
        fmt.Println("Range:", value)
    }
    fmt.Println("Done ranging")
    
    // ============================================
    // CHANNEL DIRECTIONS
    // ============================================
    // Specify if channel is send-only or receive-only
    // Improves type safety and documentation
    
    fmt.Println("\n=== Channel directions ===")
    
    ch4 := make(chan int, 5)
    
    // Function that only sends
    go producer(ch4)
    
    // Function that only receives
    consumer(ch4)
    
    // ============================================
    // SELECT STATEMENT
    // ============================================
    // Wait on multiple channel operations
    // Like switch but for channels
    
    fmt.Println("\n=== Select ===")
    
    ch5 := make(chan string)
    ch6 := make(chan string)
    
    go func() {
        time.Sleep(10 * time.Millisecond)
        ch5 <- "from channel 1"
    }()
    
    go func() {
        time.Sleep(20 * time.Millisecond)
        ch6 <- "from channel 2"
    }()
    
    // Select waits for whichever channel is ready first
    select {
    case msg1 := <-ch5:
        fmt.Println("Received", msg1)
    case msg2 := <-ch6:
        fmt.Println("Received", msg2)
    }
    
    // ============================================
    // SELECT WITH TIMEOUT
    // ============================================
    
    fmt.Println("\n=== Select with timeout ===")
    
    ch7 := make(chan string)
    
    select {
    case msg := <-ch7:
        fmt.Println("Received:", msg)
    case <-time.After(50 * time.Millisecond):
        fmt.Println("Timeout!")
    }
    
    // ============================================
    // SELECT WITH DEFAULT (NON-BLOCKING)
    // ============================================
    
    fmt.Println("\n=== Non-blocking select ===")
    
    ch8 := make(chan int)
    
    select {
    case val := <-ch8:
        fmt.Println("Received:", val)
    default:
        fmt.Println("No value available (non-blocking)")
    }
    
    // ============================================
    // WORKER POOL PATTERN
    // ============================================
    
    fmt.Println("\n=== Worker pool ===")
    
    jobs := make(chan int, 10)
    results := make(chan int, 10)
    
    // Start 3 workers
    for w := 1; w <= 3; w++ {
        go worker(w, jobs, results)
    }
    
    // Send 5 jobs
    for j := 1; j <= 5; j++ {
        jobs <- j
    }
    close(jobs)
    
    // Collect results
    for r := 1; r <= 5; r++ {
        fmt.Println("Result:", <-results)
    }
    
    // ============================================
    // FAN-OUT, FAN-IN PATTERN
    // ============================================
    
    fmt.Println("\n=== Fan-out, Fan-in ===")
    
    // Fan-out: start multiple goroutines from one input
    // Fan-in: collect results from multiple goroutines into one channel
    
    input := make(chan int)
    
    // Fan-out: two goroutines reading from same channel
    c1 := square(input)
    c2 := square(input)
    
    // Fan-in: merge channels
    out := merge(c1, c2)
    
    // Send input
    go func() {
        for i := 0; i < 5; i++ {
            input <- i
        }
        close(input)
    }()
    
    // Collect output
    for i := 0; i < 10; i++ {
        fmt.Println("Merged:", <-out)
    }
}

// Send-only channel parameter (chan<-)
func producer(out chan<- int) {
    for i := 0; i < 5; i++ {
        out <- i
    }
    close(out)
}

// Receive-only channel parameter (<-chan)
func consumer(in <-chan int) {
    for value := range in {
        fmt.Println("Consumed:", value)
    }
}

// Worker function for worker pool
func worker(id int, jobs <-chan int, results chan<- int) {
    for j := range jobs {
        fmt.Printf("Worker %d processing job %d\n", id, j)
        time.Sleep(10 * time.Millisecond)
        results <- j * 2
    }
}

// Square generator for fan-out demo
func square(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        for v := range in {
            out <- v * v
        }
        close(out)
    }()
    return out
}

// Merge multiple channels (fan-in)
func merge(cs ...<-chan int) <-chan int {
    var wg sync.WaitGroup
    out := make(chan int)
    
    // Start an output goroutine for each input channel
    output := func(c <-chan int) {
        defer wg.Done()
        for v := range c {
            out <- v
        }
    }
    
    wg.Add(len(cs))
    for _, c := range cs {
        go output(c)
    }
    
    // Start a goroutine to close out once all inputs are done
    go func() {
        wg.Wait()
        close(out)
    }()
    
    return out
}