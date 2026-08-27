#include <iostream>
#include <string>

int main() {
    // Implicit conversion (safe)
    int num = 100;
    double decimalNum = num;
    long bigNum = num;
    
    std::cout << "Implicit: " << decimalNum << std::endl;
    
    // Explicit conversion (C-style cast)
    double pi = 3.99;
    int intPi = (int)pi;
    std::cout << "C-style cast: " << intPi << std::endl;
    
    // C++ style casts
    double value = 3.14;
    int intValue = static_cast<int>(value);
    std::cout << "static_cast: " << intValue << std::endl;
    
    // String to number
    std::string numStr = "123";
    int parsed = std::stoi(numStr);
    double parsedDouble = std::stod(numStr);
    long parsedLong = std::stol(numStr);
    
    std::cout << "stoi: " << parsed << std::endl;
    std::cout << "stod: " << parsedDouble << std::endl;
    
    // Number to string
    int number = 42;
    std::string strNum = std::to_string(number);
    double d = 3.14;
    std::string strDouble = std::to_string(d);
    
    std::cout << "to_string int: " << strNum << std::endl;
    std::cout << "to_string double: " << strDouble << std::endl;
    
    // char to int (ASCII value)
    char ch = 'A';
    int ascii = static_cast<int>(ch);
    std::cout << "ASCII of 'A': " << ascii << std::endl;
    
    return 0;
}