#include <stdio.h>
#include <string.h>

typedef int Integer;
typedef float Real;
typedef char String[100];
typedef unsigned long ulong;

typedef struct Point
{
    int x;
    int y;
} Point;

typedef struct Rectangle
{
    Point topLeft;
    Point bottomRight;
} Rectangle;

typedef enum Color
{
    RED,
    GREEN,
    BLUE
} Color;

typedef int (*MathOperation)(int, int);

int add(int a, int b)
{
    return a + b;
}

int multiply(int a, int b)
{
    return a * b;
}

typedef struct Node
{
    int data;
    struct Node *next;
} Node;

int main()
{
    Integer num = 42;
    Real pi = 3.14159f;
    String name;
    ulong bigNum = 1234567890;

    strcpy(name, "Alice");
    printf("Integer: %d\n", num);
    printf("Real: %.5f\n", pi);
    printf("String: %s\n", name);
    printf("Ulong: %lu\n", bigNum);

    Point p1 = {10, 20};
    Point p2 = {30, 40};
    printf("\nPoint 1: (%d, %d)\n", p1.x, p1.y);

    Rectangle rect = {{0, 10}, {5, 0}};
    printf("Rectangle: (%d,%d) to (%d,%d)\n", rect.topLeft.x, rect.topLeft.y, rect.bottomRight.x, rect.bottomRight.y);

    Color c = GREEN;
    printf("\nColor value: %d\n", c);

    MathOperation op = add;
    printf("\n5 + 3 = %d\n", op(5, 3));
    op = multiply;
    printf("5 * 3 = %d\n", op(5, 3));

    Node n1 = {10, NULL};
    Node n2 = {20, &n1};
    printf("\nLinked node: %d -> %d\n", n2.data, n2.next->data);

    typedef Integer Counter;
    Counter counter = 0;
    printf("\nCounter: %d\n", counter);

    return 0;
}