#include <stdio.h>

#define PI 3.14159
#define SQUARE(x) ((x) * (x))
#define CUBE(x) ((x) * (x) * (x))
#define MAX(a, b) ((a) > (b) ? (a) : (b))
#define MIN(a, b) ((a) < (b) ? (a) : (b))
#define SWAP(a, b, type) \
    do                   \
    {                    \
        type temp = a;   \
        a = b;           \
        b = temp;        \
    } while (0)

#define DEBUG_PRINT(fmt, ...) printf("[DEBUG] " fmt "\n", __VA_ARGS__)
#define LOG(msg) printf("[LOG] %s:%d - %s\n", __FILE__, __LINE__, msg)

#define STRINGIFY(x) #x
#define CONCAT(a, b) a##b

int main()
{
    printf("PI = %.5f\n", PI);
    printf("Area of circle (r=5): %.2f\n", PI * SQUARE(5));

    printf("\nSQUARE(5) = %d\n", SQUARE(5));
    printf("SQUARE(2+3) = %d\n", SQUARE(2 + 3));
    printf("MAX(10, 20) = %d\n", MAX(10, 20));
    printf("MIN(10, 20) = %d\n", MIN(10, 20));

    int x = 10, y = 20;
    printf("\nBefore SWAP: x=%d, y=%d\n", x, y);
    SWAP(x, y, int);
    printf("After SWAP: x=%d, y=%d\n", x, y);

    float a = 1.5f, b = 2.5f;
    printf("Before SWAP: a=%.2f, b=%.2f\n", a, b);
    SWAP(a, b, float);
    printf("After SWAP: a=%.2f, b=%.2f\n", a, b);

    DEBUG_PRINT("Value of x is %d", x);
    LOG("Program running");

    printf("\nSTRINGIFY(Hello) = %s\n", STRINGIFY(Hello));
    printf("STRINGIFY(123) = %s\n", STRINGIFY(123));

    int CONCAT(var, 1) = 100;
    int CONCAT(var, 2) = 200;
    printf("\nvar1 = %d, var2 = %d\n", var1, var2);

    return 0;
}