#include <iostream>
#include <vector>
#include <string>

int main() {
    // For loop
    std::cout << "For loop:" << std::endl;
    for (int i = 1; i <= 5; i++) {
        std::cout << "  Count: " << i << std::endl;
    }
    
    // While loop
    std::cout << "While loop:" << std::endl;
    int count = 1;
    while (count <= 5) {
        std::cout << "  Count: " << count << std::endl;
        count++;
    }
    
    // Do-While loop
    std::cout << "Do-While loop:" << std::endl;
    int num = 1;
    do {
        std::cout << "  Number: " << num << std::endl;
        num++;
    } while (num <= 5);
    
    // Range-based for loop (C++11, like foreach)
    std::cout << "Range-based for:" << std::endl;
    std::vector<std::string> fruits = {"Apple", "Banana", "Cherry"};
    for (const std::string& fruit : fruits) {
        std::cout << "  Fruit: " << fruit << std::endl;
    }
    
    // Range-based for with auto (C++11)
    std::cout << "With auto:" << std::endl;
    for (const auto& fruit : fruits) {
        std::cout << "  Fruit: " << fruit << std::endl;
    }
    
    // Break and Continue
    std::cout << "Break example:" << std::endl;
    for (int i = 0; i < 10; i++) {
        if (i == 5) break;
        std::cout << "  " << i << std::endl;
    }
    
    std::cout << "Continue example:" << std::endl;
    for (int i = 0; i < 5; i++) {
        if (i == 2) continue;
        std::cout << "  " << i << std::endl;
    }
    
    return 0;
}