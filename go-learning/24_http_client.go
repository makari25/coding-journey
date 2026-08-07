package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "io"
    "log"
    "net/http"
    "time"
)

func main() {
    // ============================================
    // HTTP CLIENT IN GO
    // ============================================
    // Go has a powerful HTTP client in stdlib
    // Unlike Python's requests library (simpler API)
    // More control but more verbose
    
    // Note: Run the server (23_http_server.go) first for full demo
    // These examples work with any HTTP endpoint
    
    // ============================================
    // SIMPLE GET REQUEST
    // ============================================
    
    fmt.Println("=== Simple GET ===")
    
    // Make request
    resp, err := http.Get("https://httpbin.org/get")
    if err != nil {
        log.Fatal(err)
    }
    defer resp.Body.Close()  // Always close response body!
    
    // Read response body
    body, err := io.ReadAll(resp.Body)
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Println("Status:", resp.Status)
    fmt.Println("Body:", string(body)[:100], "...")
    
    // ============================================
    // GET WITH CUSTOM CLIENT
    // ============================================
    
    fmt.Println("\n=== Custom client ===")
    
    // Create client with timeout
    // Default client has no timeout - can hang forever!
    client := &http.Client{
        Timeout: 10 * time.Second,
    }
    
    resp, err = client.Get("https://httpbin.org/get")
    if err != nil {
        log.Fatal(err)
    }
    defer resp.Body.Close()
    
    body, _ = io.ReadAll(resp.Body)
    fmt.Println("Status:", resp.Status)
    
    // ============================================
    // GET WITH QUERY PARAMETERS
    // ============================================
    
    fmt.Println("\n=== GET with query params ===")
    
    // Build URL with query parameters
    req, err := http.NewRequest("GET", "https://httpbin.org/get", nil)
    if err != nil {
        log.Fatal(err)
    }
    
    // Add query parameters
    q := req.URL.Query()
    q.Add("name", "Go")
    q.Add("version", "1.22")
    req.URL.RawQuery = q.Encode()
    
    resp, err = client.Do(req)
    if err != nil {
        log.Fatal(err)
    }
    defer resp.Body.Close()
    
    body, _ = io.ReadAll(resp.Body)
    fmt.Println("Response:", string(body)[:200])
    
    // ============================================
    // POST REQUEST WITH JSON
    // ============================================
    
    fmt.Println("\n=== POST with JSON ===")
    
    // Data to send
    data := map[string]string{
        "name":  "John Doe",
        "email": "john@example.com",
    }
    
    jsonData, err := json.Marshal(data)
    if err != nil {
        log.Fatal(err)
    }
    
    // Create POST request
    resp, err = http.Post(
        "https://httpbin.org/post",
        "application/json",
        bytes.NewBuffer(jsonData),
    )
    if err != nil {
        log.Fatal(err)
    }
    defer resp.Body.Close()
    
    body, _ = io.ReadAll(resp.Body)
    fmt.Println("Response:", string(body)[:200])
    
    // ============================================
    // POST WITH FULL CONTROL
    // ============================================
    
    fmt.Println("\n=== POST with full control ===")
    
    jsonData, _ = json.Marshal(data)
    
    req, err = http.NewRequest("POST", "https://httpbin.org/post", bytes.NewBuffer(jsonData))
    if err != nil {
        log.Fatal(err)
    }
    
    // Set headers
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Authorization", "Bearer token123")
    req.Header.Set("X-Custom-Header", "custom-value")
    
    resp, err = client.Do(req)
    if err != nil {
        log.Fatal(err)
    }
    defer resp.Body.Close()
    
    body, _ = io.ReadAll(resp.Body)
    fmt.Println("Response:", string(body)[:200])
    
    // ============================================
    // PARSE JSON RESPONSE
    // ============================================
    
    fmt.Println("\n=== Parse JSON response ===")
    
    resp, err = http.Get("https://httpbin.org/json")
    if err != nil {
        log.Fatal(err)
    }
    defer resp.Body.Close()
    
    // Decode directly into struct
    var result APIResponse
    err = json.NewDecoder(resp.Body).Decode(&result)
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Println("Slideshow title:", result.Slideshow.Title)
    if len(result.Slideshow.Slides) > 0 {
        fmt.Println("First slide title:", result.Slideshow.Slides[0].Title)
    }
    
    // ============================================
    // ERROR HANDLING
    // ============================================
    
    fmt.Println("\n=== Error handling ===")
    
    // Handle non-2xx responses
    resp, err = http.Get("https://httpbin.org/status/404")
    if err != nil {
        log.Fatal(err)
    }
    defer resp.Body.Close()
    
    if resp.StatusCode >= 400 {
        fmt.Printf("Error: HTTP %d - %s\n", resp.StatusCode, resp.Status)
    } else {
        fmt.Println("Success:", resp.Status)
    }
    
    // Handle network errors
    _, err = http.Get("http://localhost:99999")  // Invalid port
    if err != nil {
        fmt.Println("Network error:", err)
    }
    
    // ============================================
    // COMPARISON WITH OTHER LANGUAGES
    // ============================================
    /*
    Python (requests):
      import requests
      resp = requests.get("https://api.example.com")
      data = resp.json()
      
    JavaScript (fetch):
      const resp = await fetch("https://api.example.com");
      const data = await resp.json();
      
    Go:
      resp, err := http.Get("https://api.example.com")
      if err != nil { return err }
      defer resp.Body.Close()
      var data MyStruct
      json.NewDecoder(resp.Body).Decode(&data)
      
    Go is more verbose but:
    - Explicit error handling
    - No hidden exceptions
    - Full control over timeouts, headers
    - No external dependencies
    */
}

// Struct for parsing httpbin.org/json response
type APIResponse struct {
    Slideshow struct {
        Title  string `json:"title"`
        Slides []struct {
            Title string   `json:"title"`
            Items []string `json:"items"`
        } `json:"slides"`
    } `json:"slideshow"`
}