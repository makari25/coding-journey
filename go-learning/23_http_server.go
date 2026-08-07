package main

import (
    "encoding/json"
    "fmt"
    "io"
    "log"
    "net/http"
    "time"
)

func main() {
    // ============================================
    // HTTP SERVER IN GO
    // ============================================
    // Go has a powerful HTTP server in stdlib
    // Unlike Node.js/Express: no framework needed for basic server
    // Unlike Python: no Flask/Django needed for simple APIs
    
    // ============================================
    // SIMPLE SERVER
    // ============================================
    
    // Register handler for route
    http.HandleFunc("/", homeHandler)
    http.HandleFunc("/hello", helloHandler)
    http.HandleFunc("/json", jsonHandler)
    http.HandleFunc("/headers", headersHandler)
    http.HandleFunc("/query", queryHandler)
    
    // POST endpoints
    http.HandleFunc("/post", postHandler)
    
    // Middleware-style logging (manual)
    http.HandleFunc("/timed", loggingMiddleware(timedHandler))
    
    // ============================================
    // HTTP METHODS
    // ============================================
    
    // Method-specific handling (manual check)
    http.HandleFunc("/method", methodHandler)
    
    // ============================================
    // START SERVER
    // ============================================
    
    port := ":8080"
    fmt.Printf("Server starting on http://localhost%s\n", port)
    fmt.Println("Try these URLs:")
    fmt.Println("  http://localhost:8080/")
    fmt.Println("  http://localhost:8080/hello")
    fmt.Println("  http://localhost:8080/json")
    fmt.Println("  http://localhost:8080/headers")
    fmt.Println("  http://localhost:8080/query?name=Go&version=1.22")
    fmt.Println("  http://localhost:8080/timed")
    fmt.Println("\nUse curl for POST:")
    fmt.Println("  curl -X POST -d '{\"name\":\"test\"}' http://localhost:8080/post")
    fmt.Println("  curl -X PUT http://localhost:8080/method")
    
    // Start server (blocks)
    log.Fatal(http.ListenAndServe(port, nil))
}

// ============================================
// HANDLER FUNCTIONS
// ============================================

// All handlers have same signature: func(http.ResponseWriter, *http.Request)
// Unlike Express: (req, res) => {}
// Unlike Flask: @app.route("/")

// Basic handler
func homeHandler(w http.ResponseWriter, r *http.Request) {
    // w = response writer (send data back)
    // r = request (incoming data)
    
    w.Header().Set("Content-Type", "text/html")
    io.WriteString(w, `
        <h1>Welcome to Go HTTP Server!</h1>
        <p>Go to <a href="/hello">/hello</a> for a greeting</p>
        <p>Go to <a href="/json">/json</a> for JSON response</p>
    `)
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "text/plain")
    io.WriteString(w, "Hello, World!")
}

// JSON response handler
func jsonHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    
    response := map[string]interface{}{
        "message": "This is JSON",
        "time":    time.Now().Format(time.RFC3339),
        "number":  42,
    }
    
    json.NewEncoder(w).Encode(response)
}

// Show request headers
func headersHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    
    headers := make(map[string]string)
    for key, values := range r.Header {
        headers[key] = values[0]  // First value for each header
    }
    
    json.NewEncoder(w).Encode(map[string]interface{}{
        "method":  r.Method,
        "path":    r.URL.Path,
        "headers": headers,
    })
}

// Query parameters
func queryHandler(w http.ResponseWriter, r *http.Request) {
    // r.URL.Query() parses query string
    // Like req.query in Express, request.args in Flask
    query := r.URL.Query()
    
    name := query.Get("name")    // Returns "" if not found
    version := query.Get("version")
    
    // Check if parameter exists
    _, hasName := query["name"]
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]interface{}{
        "name":         name,
        "version":      version,
        "hasNameParam": hasName,
        "allParams":    query,
    })
}

// POST handler - read request body
func postHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }
    
    // Read body
    body, err := io.ReadAll(r.Body)
    if err != nil {
        http.Error(w, "Error reading body", http.StatusBadRequest)
        return
    }
    defer r.Body.Close()
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]interface{}{
        "received": string(body),
        "length":   len(body),
        "method":   r.Method,
    })
}

// Method-specific handling
func methodHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    
    switch r.Method {
    case http.MethodGet:
        json.NewEncoder(w).Encode(map[string]string{"method": "GET"})
    case http.MethodPost:
        json.NewEncoder(w).Encode(map[string]string{"method": "POST"})
    case http.MethodPut:
        json.NewEncoder(w).Encode(map[string]string{"method": "PUT"})
    case http.MethodDelete:
        json.NewEncoder(w).Encode(map[string]string{"method": "DELETE"})
    default:
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
    }
}

// Handler with timing
func timedHandler(w http.ResponseWriter, r *http.Request) {
    start := time.Now()
    
    // Simulate work
    time.Sleep(100 * time.Millisecond)
    
    duration := time.Since(start)
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]interface{}{
        "message": "Completed",
        "duration_ms": duration.Milliseconds(),
    })
}

// Simple middleware pattern
// In Go, middleware is just a function that wraps a handler
// Unlike Express: app.use(middleware)
func loggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        
        // Call the actual handler
        next(w, r)
        
        // Log after handler completes
        log.Printf("%s %s - %v", r.Method, r.URL.Path, time.Since(start))
    }
}