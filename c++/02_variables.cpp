#include <iostream>
#include <string>

int main (){
    int age = 25;
    long bigNumber = 900000000000L;
    long long hugeNumber = 900000000000000LL;
    short smallNumber = 32457;
    unsigned int positiveOnly = 42;

    float price = 19.99f;
    double pi = 3.1245334946457567;
    long double precise = 3.141592657483948947929235;

    char grade = 'A';
    bool isActive = true;
    bool isDeleted = false;
    std::string name = "John Doe";

    const double GRAVITY = 9.81;
    constexpr int MAX_SIZE = 100;

    std::cout << "Name: " << name << ", Age: " << age << std::endl;
    std::cout << "Grade: " << grade << ", Active: "<< isActive << std::endl;
    std::cout << " Pi: " << pi << ", Gravity" << GRAVITY << std::endl;
    std::cout << "Max size" << MAX_SIZE << std::endl;

    return 0;
}