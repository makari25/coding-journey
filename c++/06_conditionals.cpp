#include <iostream>
#include <string>

int main() {
    int score = 85;
    
    // Simple if-else
    if (score >= 60) {
        std::cout << "Passed" << std::endl;
    } else {
        std::cout << "Failed" << std::endl;
    }
    
    // if-else if-else ladder
    if (score >= 90) {
        std::cout << "Grade: A" << std::endl;
    } else if (score >= 80) {
        std::cout << "Grade: B" << std::endl;
    } else if (score >= 70) {
        std::cout << "Grade: C" << std::endl;
    } else if (score >= 60) {
        std::cout << "Grade: D" << std::endl;
    } else {
        std::cout << "Grade: F" << std::endl;
    }
    
    // Switch statement
    std::string day = "Monday";
    
    if (day == "Monday" || day == "Tuesday" || day == "Wednesday" ||
        day == "Thursday" || day == "Friday") {
        std::cout << "Weekday" << std::endl;
    } else if (day == "Saturday" || day == "Sunday") {
        std::cout << "Weekend" << std::endl;
    } else {
        std::cout << "Invalid day" << std::endl;
    }
    
    // Switch with int (strings not allowed in switch before C++11, 
    // and even then not recommended)
    int month = 3;
    switch (month) {
        case 1:
        case 3:
        case 5:
        case 7:
        case 8:
        case 10:
        case 12:
            std::cout << "31 days" << std::endl;
            break;
        case 4:
        case 6:
        case 9:
        case 11:
            std::cout << "30 days" << std::endl;
            break;
        case 2:
            std::cout << "28 or 29 days" << std::endl;
            break;
        default:
            std::cout << "Invalid month" << std::endl;
    }
    
    // C++17: if with initializer
    if (int x = 10; x > 5) {
        std::cout << "x is " << x << " (greater than 5)" << std::endl;
    }
    
    return 0;
}