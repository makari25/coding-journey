package main

import (
    "fmt"
    
    // Import with alias - useful for conflicting names
    str "strings"
    
    // Blank import - runs package's init() function
    // _ "github.com/lib/pq"  // Would register database driver
)

func main() {
    // ============================================
    // PACKAGES IN GO
    // ============================================
    // Go organizes code into packages
    // Like Java's packages, Python's modules
    // But simpler - just a directory of .go files
    
    // ============================================
    // STANDARD LIBRARY PACKAGES
    // ============================================
    
    fmt.Println("=== Standard library ===")
    
    // fmt - formatting and I/O
    fmt.Println("fmt: Hello, World!")
    
    // strings - string operations
    fmt.Println("strings.Contains:", str.Contains("hello", "ell"))
    fmt.Println("strings.ToUpper:", str.ToUpper("hello"))
    fmt.Println("strings.Split:", str.Split("a,b,c", ","))
    
    // math - mathematical functions
    // import "math"
    // math.Sqrt(16)  // 4
    
    // ============================================
    // IMPORT STYLES
    // ============================================
    
    fmt.Println("\n=== Import styles ===")
    
    // Multiple imports (grouped - preferred)
    // import (
    //     "fmt"
    //     "strings"
    // )
    
    // Single import
    // import "fmt"
    
    // Aliased import
    fmt.Println("Aliased:", str.Join([]string{"a", "b"}, "-"))
    
    // Blank import (for side effects only)
    // import _ "github.com/lib/pq"
    
    // Dot import (brings names into current namespace - AVOID!)
    // import . "fmt"
    // Then can use Println instead of fmt.Println
    // NOT RECOMMENDED - causes naming conflicts
    
    // ============================================
    // PACKAGE NAMING CONVENTIONS
    // ============================================
    /*
    - Lowercase, single word: "fmt", "strings", "http"
    - No underscores or mixedCase
    - Short but descriptive
    - Don't use "util", "common", "base" - too vague
    - Package name = directory name
    
    Good:  "json", "http", "os", "time"
    Bad:   "jsonParser", "http_client", "myUtils"
    */
    
    fmt.Println("\n=== Package visibility ===")
    
    // Exported (public) - starts with capital letter
    // Accessible from other packages
    exported := "I'm exported"
    fmt.Println(exported)
    
    // Unexported (private) - starts with lowercase
    // Only accessible within same package
    // unexported := "I'm private"  // Can't access from here (main package)
    
    // ============================================
    // CREATING YOUR OWN PACKAGE
    // ============================================
    /*
    To create a package "mymath":
    
    1. Create directory: mymath/
    2. Create file: mymath/add.go
       package mymath
       
       func Add(a, b int) int {
           return a + b
       }
       
    3. Use in main:
       import "go-learning/mymath"
       result := mymath.Add(1, 2)
    */
    
    fmt.Println("\n=== Init functions ===")
    // Each package can have init() functions
    // Called automatically before main()
    // Used for setup, registration, validation
    // Can have multiple init() per package (called in order)
    
    // init() runs:
    // 1. All imported packages' init() first
    // 2. Then current package's init()
    // 3. Then main()
    
    // ============================================
    // GO MODULES
    // ============================================
    /*
    Go modules manage dependencies and versions
    
    Current module defined in go.mod:
      module go-learning
      go 1.22
    
    Common commands:
      go mod init <name>    - Initialize new module
      go mod tidy           - Clean up dependencies
      go mod download       - Download dependencies
      go mod vendor         - Copy deps to vendor/
      go get <package>      - Add/update dependency
      go list -m all        - List all dependencies
    */
    
    fmt.Println("Module system manages imports and versions")
}

// init function - runs before main, automatically called
func init() {
    fmt.Println("init() called before main()")
}

// Can have multiple init functions
func init() {
    fmt.Println("Second init() also called")
}