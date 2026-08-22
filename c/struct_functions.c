#include <stdio.h>
#include <string.h>

struct Rectangle
{
    float length;
    float width;
};

float calculateArea(struct Rectangle r)
{
    return r.length * r.width;
}

float calculatePerimeter(struct Rectangle r)
{
    return 2 * (r.length + r.width);
}

void scaleRectangle(struct Rectangle *r, float factor)
{
    r->length *= factor;
    r->width *= factor;
}

struct Rectangle createRectangle(float length, float width)
{
    struct Rectangle r;
    r.length = length;
    r.width = width;
    return r;
}

void printRectangle(struct Rectangle r)
{
    printf("Rectangle: %.2f x %.2f\n", r.length, r.width);
    printf("Area: %.2f\n", calculateArea(r));
    printf("Perimeter: %.2f\n", calculatePerimeter(r));
}

int main()
{
    struct Rectangle r1 = {5.0, 3.0};

    printf("Original rectangle:\n");
    printRectangle(r1);

    printf("\nAfter scaling by 2:\n");
    scaleRectangle(&r1, 2.0);
    printRectangle(r1);

    printf("\nCreated with function:\n");
    struct Rectangle r2 = createRectangle(10.0, 6.0);
    printRectangle(r2);

    printf("\nPassing by value - original unchanged:\n");
    struct Rectangle r3 = r1;
    scaleRectangle(&r3, 0.5);
    printf("Scaled copy: ");
    printRectangle(r3);
    printf("Original: ");
    printRectangle(r1);

    return 0;
}