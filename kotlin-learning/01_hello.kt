fun main () {
    println("Hello World")

    val language = "Kotlin"
    println("Welcome to $language!")

    val year = 2026
    // Fixed: The exclamation mark is now outside the curly braces
    println("Started at the year ${year}.") 

    val multiline = """
    This is a 
    multiline string 
    without escape sequences.
    """.trimIndent() // removes common indentation
    println(multiline)
}
//kotlinc 01_hello.kt -include-runtime -d hello.jar && java -jar hello.jar
