#include <stdio.h>
#define PI 3.14159
#define MAX_SIZE 100

int main () 
{
   const int  DAYS_IN_WEEK = 7;
   const float GRAVITY = 9.81f;
   //const char NEWLINE = "\n";

   printf("PI: %.5f\n", PI);
   printf("MAX_SIZE: %d\n", MAX_SIZE);
   printf("Days in week: %d\n", DAYS_IN_WEEK);
   printf("Gravity: %.2f\n", GRAVITY);

   int radius = 5;
   double area = PI * radius * radius;
   printf("Area of a circle: %.2lf\n", area);

   return 0;
}