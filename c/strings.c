#include <stdio.h>

int main()
{
    char str1[] = "Hello";
    char str2[] = {'W', 'o', 'r', 'l', 'd', '\0'};
    char str3[20];

    printf("String 1: %s\n", str1);
    printf("String 2: %s\n", str2);

    printf("\nString length (manual):\n");
    int len = 0;
    while (str1[len] != '\0')
    {
        len++;
    }
    printf("Length of '%s' = %d\n", str1, len);

    printf("\nCopy string:\n");
    int i;
    for (i = 0; str1[i] != '\0'; i++)
    {
        str3[i] = str1[i];
    }
    str3[i] = '\0';
    printf("Copied string: %s\n", str3);

    printf("\nConcatenate strings:\n");
    int j;
    for (j = 0; str3[j] != '\0'; j++)
    {
    }
    for (i = 0; str2[i] != '\0'; i++)
    {
        str3[j + i] = str2[i];
    }
    str3[j + i] = '\0';
    printf("Concatenated: %s\n", str3);

    printf("\nCompare strings:\n");
    char s1[] = "Apple";
    char s2[] = "Apple";
    char s3[] = "Banana";

    int k;
    int same1 = 1;
    for (k = 0; s1[k] != '\0' || s2[k] != '\0'; k++)
    {
        if (s1[k] != s2[k])
        {
            same1 = 0;
            break;
        }
    }
    printf("'%s' and '%s' are %s\n", s1, s2, same1 ? "Same" : "Different");

    int same2 = 1;
    for (k = 0; s1[k] != '\0' || s3[k] != '\0'; k++)
    {
        if (s1[k] != s3[k])
        {
            same2 = 0;
            break;
        }
    }
    printf("'%s' and '%s' are %s\n", s1, s3, same2 ? "Same" : "Different");

    printf("\nReverse string:\n");
    char original[] = "Programming";
    char reversed[20];
    int length = 0;
    while (original[length] != '\0')
    {
        length++;
    }
    for (i = 0; i < length; i++)
    {
        reversed[i] = original[length - 1 - i];
    }
    reversed[length] = '\0';
    printf("Original: %s\n", original);
    printf("Reversed: %s\n", reversed);

    return 0;
}