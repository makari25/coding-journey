#include <iostream>
#include <string>
#include <algorithm>

int main() {
    // String creation
    std::string firstName = "John";
    std::string lastName = "Doe";
    std::string fullName = firstName + " " + lastName;
    
    std::cout << "Full name: " << fullName << std::endl;
    
    // String properties
    std::cout << "Length: " << fullName.length() << std::endl;
    std::cout << "Size: " << fullName.size() << std::endl;
    std::cout << "Empty: " << fullName.empty() << std::endl;
    std::cout << "Capacity: " << fullName.capacity() << std::endl;
    
    // Access characters
    std::cout << "First char: " << fullName[0] << std::endl;
    std::cout << "At: " << fullName.at(0) << std::endl;
    
    // Modification
    fullName[0] = 'j';
    std::cout << "After modify: " << fullName << std::endl;
    fullName = "John Doe";  // Reset
    
    // Substring
    std::string sub = fullName.substr(0, 4);
    std::cout << "Substring: " << sub << std::endl;
    
    // Find
    size_t pos = fullName.find("Doe");
    if (pos != std::string::npos) {
        std::cout << "Found 'Doe' at: " << pos << std::endl;
    }
    
    std::cout << "Contains 'John': " << (fullName.find("John") != std::string::npos) << std::endl;
    
    // Replace
    std::string replaced = fullName;
    replaced.replace(0, 4, "Jane");
    std::cout << "Replaced: " << replaced << std::endl;
    
    // Insert and Erase
    std::string text = "Hello World";
    text.insert(5, " Beautiful");
    std::cout << "After insert: " << text << std::endl;
    text.erase(5, 10);
    std::cout << "After erase: " << text << std::endl;
    
    // Compare
    std::string a = "hello";
    std::string b = "HELLO";
    std::cout << "Equal: " << (a == b) << std::endl;
    
    // Convert to uppercase/lowercase
    std::string upper = firstName;
    std::string lower = firstName;
    std::transform(upper.begin(), upper.end(), upper.begin(), ::toupper);
    std::transform(lower.begin(), lower.end(), lower.begin(), ::tolower);
    std::cout << "Upper: " << upper << std::endl;
    std::cout << "Lower: " << lower << std::endl;
    
    // C-string conversion
    const char* cstr = fullName.c_str();
    
    // String iteration
    std::cout << "Characters: ";
    for (char c : fullName) {
        std::cout << c << " ";
    }
    std::cout << std::endl;
    
    return 0;
}