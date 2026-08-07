package main

import (
    "bufio"
    "fmt"
    "io"
    "os"
    "path/filepath"
    "strings"
)

func main() {
    // ============================================
    // FILE I/O IN GO
    // ============================================
    // Go's file I/O is in the "os" and "io" packages
    // Unlike Python's open() built-in
    // More explicit error handling required
    
    // ============================================
    // WRITING FILES
    // ============================================
    
    fmt.Println("=== Writing files ===")
    
    // Method 1: os.WriteFile - simple, writes all at once
    err := os.WriteFile("test1.txt", []byte("Hello, World!\n"), 0644)
    if err != nil {
        fmt.Println("Error writing file:", err)
        return
    }
    fmt.Println("Wrote test1.txt")
    
    // Method 2: os.Create + Write - more control
    file, err := os.Create("test2.txt")
    if err != nil {
        fmt.Println("Error creating file:", err)
        return
    }
    defer file.Close()  // Always close!
    
    file.WriteString("Line 1\n")
    file.WriteString("Line 2\n")
    file.Write([]byte("Line 3\n"))
    fmt.Println("Wrote test2.txt")
    
    // ============================================
    // READING FILES
    // ============================================
    
    fmt.Println("\n=== Reading files ===")
    
    // Method 1: os.ReadFile - read entire file into memory
    // Like Python's read()
    data, err := os.ReadFile("test1.txt")
    if err != nil {
        fmt.Println("Error reading file:", err)
        return
    }
    fmt.Println("ReadFile:", string(data))
    
    // Method 2: os.Open + Read - streaming read
    file2, err := os.Open("test2.txt")
    if err != nil {
        fmt.Println("Error opening file:", err)
        return
    }
    defer file2.Close()
    
    buf := make([]byte, 100)
    n, err := file2.Read(buf)
    if err != nil && err != io.EOF {
        fmt.Println("Error reading:", err)
        return
    }
    fmt.Printf("Read %d bytes: %s", n, string(buf[:n]))
    
    // ============================================
    // READING LINE BY LINE (Most Common!)
    // ============================================
    
    fmt.Println("\n=== Reading line by line ===")
    
    file3, err := os.Open("test2.txt")
    if err != nil {
        fmt.Println("Error:", err)
        return
    }
    defer file3.Close()
    
    // bufio.Scanner is the standard way to read lines
    // Like Python's "for line in file:" but more explicit
    scanner := bufio.NewScanner(file3)
    lineNum := 1
    for scanner.Scan() {
        fmt.Printf("Line %d: %s\n", lineNum, scanner.Text())
        lineNum++
    }
    
    if err := scanner.Err(); err != nil {
        fmt.Println("Scanner error:", err)
    }
    
    // ============================================
    // APPENDING TO FILES
    // ============================================
    
    fmt.Println("\n=== Appending to files ===")
    
    // os.OpenFile with O_APPEND flag
    file4, err := os.OpenFile("test1.txt", os.O_APPEND|os.O_WRONLY, 0644)
    if err != nil {
        fmt.Println("Error:", err)
        return
    }
    defer file4.Close()
    
    file4.WriteString("Appended line!\n")
    fmt.Println("Appended to test1.txt")
    
    // Read to verify
    data, _ = os.ReadFile("test1.txt")
    fmt.Println("After append:", string(data))
    
    // ============================================
    // FILE INFO
    // ============================================
    
    fmt.Println("\n=== File info ===")
    
    info, err := os.Stat("test1.txt")
    if err != nil {
        fmt.Println("Error:", err)
        return
    }
    
    fmt.Println("Name:", info.Name())
    fmt.Println("Size:", info.Size(), "bytes")
    fmt.Println("IsDir:", info.IsDir())
    fmt.Println("Mode:", info.Mode())
    fmt.Println("ModTime:", info.ModTime())
    
    // ============================================
    // DIRECTORY OPERATIONS
    // ============================================
    
    fmt.Println("\n=== Directory operations ===")
    
    // Create directory
    err = os.Mkdir("testdir", 0755)
    if err != nil && !os.IsExist(err) {
        fmt.Println("Error creating dir:", err)
    }
    
    // Create nested directories (like mkdir -p)
    err = os.MkdirAll("testdir/nested/deep", 0755)
    if err != nil {
        fmt.Println("Error:", err)
    }
    fmt.Println("Created directories")
    
    // Read directory contents
    entries, err := os.ReadDir("testdir")
    if err != nil {
        fmt.Println("Error:", err)
        return
    }
    
    fmt.Println("Directory contents:")
    for _, entry := range entries {
        fmt.Printf("  %s (dir: %v)\n", entry.Name(), entry.IsDir())
    }
    
    // ============================================
    // PATH OPERATIONS
    // ============================================
    
    fmt.Println("\n=== Path operations ===")
    
    path := "/home/user/documents/file.txt"
    
    fmt.Println("Dir:", filepath.Dir(path))       // /home/user/documents
    fmt.Println("Base:", filepath.Base(path))      // file.txt
    fmt.Println("Ext:", filepath.Ext(path))        // .txt
    fmt.Println("Join:", filepath.Join("dir", "subdir", "file.txt"))
    
    // Walk directory tree
    fmt.Println("\n=== Walking directory ===")
    filepath.Walk("testdir", func(path string, info os.FileInfo, err error) error {
        if err != nil {
            return err
        }
        indent := strings.Count(path, "/") - strings.Count("testdir", "/")
        if indent < 0 {
            indent = 0
        }
        fmt.Printf("%s%s\n", strings.Repeat("  ", indent), info.Name())
        return nil
    })
    
    // ============================================
    // CLEANUP
    // ============================================
    
    fmt.Println("\n=== Cleanup ===")
    
    os.Remove("test1.txt")
    os.Remove("test2.txt")
    os.RemoveAll("testdir")
    fmt.Println("Cleaned up test files")
    
    // ============================================
    // COMPARISON WITH OTHER LANGUAGES
    // ============================================
    /*
    Python:
      with open("file.txt", "w") as f:
          f.write("Hello")
      with open("file.txt") as f:
          for line in f:
              print(line)
    
    Java:
      try (BufferedWriter writer = Files.newBufferedWriter(path)) {
          writer.write("Hello");
      }
      try (Stream<String> lines = Files.lines(path)) {
          lines.forEach(System.out::println);
      }
    
    Go:
      file, err := os.Create("file.txt")
      if err != nil { return err }
      defer file.Close()
      file.WriteString("Hello")
      
      file, err := os.Open("file.txt")
      if err != nil { return err }
      defer file.Close()
      scanner := bufio.NewScanner(file)
      for scanner.Scan() {
          fmt.Println(scanner.Text())
      }
    */
}