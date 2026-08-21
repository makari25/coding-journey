#include <stdio.h>

int stringLength(char *str)
{
    int len = 0;
    while (*str != '\0')
    {
        len++;
        str++;
    }
    return len;
}

void stringCopy(char *dest, char *src)
{
    while (*src != '\0')
    {
        *dest = *src;
        dest++;
        src++;
    }
    *dest = '\0';
}

void stringReverse(char *str)
{
    int len = stringLength(str);
    char *start = str;
    char *end = str + len - 1;
    while (start < end)
    {
        char temp = *start;
        *start = *end;
        *end = temp;
        start++;
        end--;
    }
}

int main()
{
    char str1[] = "Hello";
    char *str2 = "World";

    printf("String as array: %s\n", str1);
    printf("String as pointer: %s\n", str2);

    printf("\nTraversing string with pointer:\n");
    char *p = str1;
    while (*p != '\0')
    {
        printf("%c ", *p);
        p++;
    }
    printf("\n");

    printf("\nString length: %d\n", stringLength(str1));

    char dest[20];
    stringCopy(dest, str1);
    printf("\nCopied string: %s\n", dest);

    char str3[] = "Programming";
    printf("\nBefore reverse: %s\n", str3);
    stringReverse(str3);
    printf("After reverse: %s\n", str3);

    printf("\nArray of strings (array of pointers):\n");
    char *names[] = {"Alice", "Bob", "Charlie", "Diana"};
    for (int i = 0; i < 4; i++)
    {
        printf("names[%d] = %s\n", i, names[i]);
    }

    return 0;
}