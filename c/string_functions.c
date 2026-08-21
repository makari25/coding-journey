#include <stdio.h>
#include <string.h>

int main()
{
    char str1[50] = "Hello";
    char str2[50] = "World";
    char str3[50];

    printf("strlen: Length of '%s' = %zu\n", str1, strlen(str1));

    strcpy(str3, str1);
    printf("\nstrcpy: Copied '%s' to str3\n", str3);

    strcat(str3, " ");
    strcat(str3, str2);
    printf("strcat: After concatenation: '%s'\n", str3);

    int result = strcmp(str1, str2);
    printf("\nstrcmp: Comparing '%s' and '%s'\n", str1, str2);
    if (result == 0)
    {
        printf("Strings are equal\n");
    }
    else if (result < 0)
    {
        printf("'%s' comes before '%s'\n", str1, str2);
    }
    else
    {
        printf("'%s' comes after '%s'\n", str1, str2);
    }

    strncpy(str3, "Safe copy example", 10);
    str3[10] = '\0';
    printf("\nstrncpy: '%s'\n", str3);

    strncat(str3, " limited", 8);
    printf("strncat: '%s'\n", str3);

    printf("\nstrncmp: Comparing first 3 chars of 'Hello' and 'Help'\n");
    result = strncmp("Hello", "Help", 3);
    printf("Result: %d (0 means equal)\n", result);

    char str4[50] = "Hello World";
    char *ptr = strchr(str4, 'o');
    if (ptr != NULL)
    {
        printf("\nstrchr: First 'o' found at position: %ld\n", ptr - str4);
    }

    ptr = strstr(str4, "World");
    if (ptr != NULL)
    {
        printf("strstr: 'World' found at position: %ld\n", ptr - str4);
    }

    printf("\nstrchr: All occurrences of 'l' in '%s'\n", str4);
    ptr = str4;
    while ((ptr = strchr(ptr, 'l')) != NULL)
    {
        printf("Found at position: %ld\n", ptr - str4);
        ptr++;
    }

    return 0;
}