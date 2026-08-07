package main

import (
    "encoding/json"
    "fmt"
    "os"
)

func main() {
    // ============================================
    // JSON IN GO
    // ============================================
    // Go's encoding/json package handles JSON
    // Unlike Python's json module (simpler API)
    // Unlike JavaScript (native JSON)
    // Go uses struct tags to map fields
    
    // ============================================
    // MARSHALING (Go -> JSON)
    // ============================================
    
    fmt.Println("=== Marshaling (Go to JSON) ===")
    
    person := PersonJSON{
        Name:  "Alice",
        Age:   25,
        Email: "alice@example.com",
    }
    
    // Marshal to JSON bytes
    jsonBytes, err := json.Marshal(person)
    if err != nil {
        fmt.Println("Error:", err)
        return
    }
    fmt.Println("JSON bytes:", jsonBytes)
    fmt.Println("JSON string:", string(jsonBytes))
    
    // MarshalIndent for pretty printing
    prettyJSON, _ := json.MarshalIndent(person, "", "  ")
    fmt.Println("Pretty JSON:")
    fmt.Println(string(prettyJSON))
    
    // ============================================
    // STRUCT TAGS
    // ============================================
    
    fmt.Println("\n=== Struct tags ===")
    
    product := Product{
        ID:          1,
        Name:        "Laptop",
        Price:       999.99,
        InternalCode: "SECRET123",  // Will be ignored in JSON
        InStock:     true,
    }
    
    productJSON, _ := json.MarshalIndent(product, "", "  ")
    fmt.Println(string(productJSON))
    // Note: InternalCode is not in JSON due to `json:"-"`
    // Note: field_name uses snake_case due to `json:"field_name"`
    
    // ============================================
    // UNMARSHALING (JSON -> Go)
    // ============================================
    
    fmt.Println("\n=== Unmarshaling (JSON to Go) ===")
    
    jsonData := `{"name":"Bob","age":30,"email":"bob@example.com"}`
    
    var person2 PersonJSON
    err = json.Unmarshal([]byte(jsonData), &person2)
    if err != nil {
        fmt.Println("Error:", err)
        return
    }
    fmt.Printf("Unmarshaled: %+v\n", person2)
    
    // Unmarshal into map (when structure unknown)
    var data map[string]interface{}
    json.Unmarshal([]byte(jsonData), &data)
    fmt.Println("Map:", data)
    fmt.Println("Name from map:", data["name"])
    
    // ============================================
    // WORKING WITH JSON ARRAYS
    // ============================================
    
    fmt.Println("\n=== JSON arrays ===")
    
    people := []PersonJSON{
        {Name: "Alice", Age: 25, Email: "alice@example.com"},
        {Name: "Bob", Age: 30, Email: "bob@example.com"},
        {Name: "Charlie", Age: 35, Email: "charlie@example.com"},
    }
    
    peopleJSON, _ := json.MarshalIndent(people, "", "  ")
    fmt.Println(string(peopleJSON))
    
    // Unmarshal array
    var people2 []PersonJSON
    json.Unmarshal(peopleJSON, &people2)
    fmt.Println("First person:", people2[0].Name)
    
    // ============================================
    // NESTED JSON
    // ============================================
    
    fmt.Println("\n=== Nested JSON ===")
    
    order := Order{
        OrderID:   "ORD-001",
        Customer:  CustomerJSON{Name: "John", Email: "john@example.com"},
        Items:     []Item{{Name: "Item1", Qty: 2}, {Name: "Item2", Qty: 1}},
        Total:     59.99,
        Shipped:   false,
    }
    
    orderJSON, _ := json.MarshalIndent(order, "", "  ")
    fmt.Println(string(orderJSON))
    
    // ============================================
    // OMITTING EMPTY/ZERO VALUES
    // ============================================
    
    fmt.Println("\n=== OmitEmpty ===")
    
    // With omitempty - zero values not included
    optional := OptionalFields{
        Name:  "Test",
        Email: "",     // Will be omitted
        Age:   0,      // Will be omitted
        Active: false, // Will be omitted
    }
    
    optJSON, _ := json.MarshalIndent(optional, "", "  ")
    fmt.Println(string(optJSON))
    
    // ============================================
    // UNKNOWN FIELDS
    // ============================================
    // By default, json.Unmarshal ignores unknown fields
    // This is different from strict mode in some languages
    
    extraJSON := `{"name":"Test","age":25,"unknown":"value"}`
    var p PersonJSON
    json.Unmarshal([]byte(extraJSON), &p)
    fmt.Println("\nUnknown field ignored:", p.Name)
    
    // To catch unknown fields, use Decoder with DisallowUnknownFields
    // decoder := json.NewDecoder(strings.NewReader(extraJSON))
    // decoder.DisallowUnknownFields()
    // decoder.Decode(&p)  // Would return error
    
    // ============================================
    // JSON FILES
    // ============================================
    
    fmt.Println("\n=== JSON files ===")
    
    // Write JSON to file
    file, _ := os.Create("data.json")
    defer file.Close()
    
    encoder := json.NewEncoder(file)
    encoder.SetIndent("", "  ")
    encoder.Encode(person)
    fmt.Println("Wrote data.json")
    
    // Read JSON from file
    file2, _ := os.Open("data.json")
    defer file2.Close()
    
    var personFromFile PersonJSON
    decoder := json.NewDecoder(file2)
    decoder.Decode(&personFromFile)
    fmt.Println("Read from file:", personFromFile.Name)
    
    // Cleanup
    os.Remove("data.json")
}

// ============================================
// STRUCT DEFINITIONS WITH JSON TAGS
// ============================================

// Basic JSON struct
type PersonJSON struct {
    Name  string `json:"name"`
    Age   int    `json:"age"`
    Email string `json:"email"`
}

// Product with various tag options
type Product struct {
    ID          int     `json:"id"`
    Name        string  `json:"product_name"`  // Custom JSON key
    Price       float64 `json:"price,string"`  // Encode as string
    InternalCode string `json:"-"`             // Never include in JSON
    InStock     bool    `json:"in_stock"`
}

// Nested structures
type CustomerJSON struct {
    Name  string `json:"name"`
    Email string `json:"email"`
}

type Item struct {
    Name string `json:"name"`
    Qty  int    `json:"quantity"`
}

type Order struct {
    OrderID  string        `json:"order_id"`
    Customer CustomerJSON  `json:"customer"`
    Items    []Item        `json:"items"`
    Total    float64       `json:"total"`
    Shipped  bool          `json:"shipped"`
}

// With omitempty tag
type OptionalFields struct {
    Name   string `json:"name"`
    Email  string `json:"email,omitempty"`   // Omit if empty string
    Age    int    `json:"age,omitempty"`      // Omit if zero
    Active bool   `json:"active,omitempty"`  // Omit if false
}