#include <iostream>

int main() {
    int a = 10, b = 3;
    
    // Arithmetic operators
    std::cout << "Add: " << (a + b) << std::endl;
    std::cout << "Sub: " << (a - b) << std::endl;
    std::cout << "Mul: " << (a * b) << std::endl;
    std::cout << "Div: " << (a / b) << std::endl;
    std::cout << "Mod: " << (a % b) << std::endl;
    
    // Floating-point division
    std::cout << "Float div: " << (10.0 / 3) << std::endl;
    
    // Increment/Decrement
    int x = 5;
    std::cout << "x++: " << (x++) << std::endl;  // Post-increment (returns 5, then becomes 6)
    std::cout << "++x: " << (++x) << std::endl;  // Pre-increment (becomes 7, returns 7)
    std::cout << "x--: " << (x--) << std::endl;  // Post-decrement
    std::cout << "--x: " << (--x) << std::endl;  // Pre-decrement
    
    // Comparison operators
    std::cout << "Equal: " << (a == b) << std::endl;
    std::cout << "Not Equal: " << (a != b) << std::endl;
    std::cout << "Greater: " << (a > b) << std::endl;
    std::cout << "Less: " << (a < b) << std::endl;
    
    // Logical operators
    bool p = true, q = false;
    std::cout << "AND: " << (p && q) << std::endl;
    std::cout << "OR: " << (p || q) << std::endl;
    std::cout << "NOT: " << (!p) << std::endl;
    
    // Bitwise operators
    int num1 = 5;  // 0101
    int num2 = 3;  // 0011
    std::cout << "AND: " << (num1 & num2) << std::endl;   // 0001 = 1
    std::cout << "OR: " << (num1 | num2) << std::endl;    // 0111 = 7
    std::cout << "XOR: " << (num1 ^ num2) << std::endl;   // 0110 = 6
    std::cout << "NOT: " << (~num1) << std::endl;
    std::cout << "Left shift: " << (num1 << 1) << std::endl;   // 1010 = 10
    std::cout << "Right shift: " << (num1 >> 1) << std::endl;  // 0010 = 2
    
    // Ternary operator
    int age = 20;
    std::string status = (age >= 18) ? "Adult" : "Minor";
    std::cout << "Status: " << status << std::endl;
    
    // Sizeof operator
    std::cout << "Size of int: " << sizeof(int) << " bytes" << std::endl;
    std::cout << "Size of double: " << sizeof(double) << " bytes" << std::endl;
    std::cout << "Size of char: " << sizeof(char) << " bytes" << std::endl;
    
    return 0;
}