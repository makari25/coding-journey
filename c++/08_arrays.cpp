#include <iostream>
#include <array>

int main() {
    // C-style array (fixed size, no bounds checking)
    int numbers[5];
    numbers[0] = 10;
    numbers[1] = 20;
    numbers[2] = 30;
    numbers[3] = 40;
    numbers[4] = 50;
    
    // Array initialization
    int scores[] = {90, 85, 78, 92, 88};
    int size = sizeof(scores) / sizeof(scores[0]);
    
    std::cout << "Array size: " << size << std::endl;
    std::cout << "First element: " << scores[0] << std::endl;
    
    // Iterate C-style array
    for (int i = 0; i < size; i++) {
        std::cout << "Score " << i << ": " << scores[i] << std::endl;
    }
    
    // Range-based for
    for (int score : scores) {
        std::cout << "Score: " << score << std::endl;
    }
    
    // 2D array
    int matrix[3][3] = {
        {1, 2, 3},
        {4, 5, 6},
        {7, 8, 9}
    };
    std::cout << "Matrix [1][1]: " << matrix[1][1] << std::endl;
    
    // C++11 std::array (preferred over C-style)
    std::array<int, 5> arr = {10, 20, 30, 40, 50};
    std::cout << "std::array size: " << arr.size() << std::endl;
    std::cout << "First: " << arr.front() << std::endl;
    std::cout << "Last: " << arr.back() << std::endl;
    
    // Iterate std::array
    for (const auto& n : arr) {
        std::cout << "Array element: " << n << std::endl;
    }
    
    // Character array (C-string)
    char name[] = "Hello";
    std::cout << "C-string: " << name << std::endl;
    
    return 0;
}