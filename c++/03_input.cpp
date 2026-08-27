#include <iostream>
#include <string>
int main () {
    std::string name;
    int age;
    double height;
    char grade;

    std::cout << "Enter your fucking name twat: ";
    std::getline(std::cin, name);

    std::cout << "Enter your age: ";
    std::cin >> age;

    std::cout <<  "Enter your height (meters): ";
    std::cin >> height;

    std::cout << " Enter your grade : ";
    std::cin >> grade;

    std::cout << "Hello " << name << "!" << std::endl;
    std::cout << "You are " << age  << " years old." << std::endl;
    std::cout << " Your height is " << height << "m" << std::endl;
    std::cout << "Your grade: " << grade << std::endl;
    return 0;
}