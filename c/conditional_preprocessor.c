#include <stdio.h>

#define DEBUG 1
#define VERSION 2
#define LANGUAGE_EN 1

int main()
{
#ifdef DEBUG
    printf("Debug mode is ON\n");
#else
    printf("Debug mode is OFF\n");
#endif

#if DEBUG == 1
    printf("Debug level: 1 (Basic)\n");
#elif DEBUG == 2
    printf("Debug level: 2 (Detailed)\n");
#elif DEBUG == 3
    printf("Debug level: 3 (Verbose)\n");
#else
    printf("Unknown debug level\n");
#endif

#if VERSION >= 2
    printf("Version %d: Advanced features enabled\n", VERSION);
#else
    printf("Version %d: Basic features only\n", VERSION);
#endif

#ifndef RELEASE
    printf("This is a development build\n");
#endif

#ifdef LANGUAGE_EN
    printf("Hello, User!\n");
#elif defined(LANGUAGE_ES)
    printf("Hola, Usuario!\n");
#elif defined(LANGUAGE_FR)
    printf("Bonjour, Utilisateur!\n");
#else
    printf("Greetings!\n");
#endif

#if defined(DEBUG) && defined(VERSION)
    printf("Debug and Version both defined\n");
#endif

#if !defined(RELEASE)
    printf("Release is not defined\n");
#endif

    return 0;
}