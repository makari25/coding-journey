import java.io.IOException

class InvalidEmailException(message: String) : Exception(message)

fun validateEmail(email: String) {
    if (!email.contains("@")) {
        throw InvalidEmailException("Email must contain @")
    }
}

fun main() {
    try {
        val result = 10 / 0
    } catch (e: ArithmeticException) {
        println("Caught math error: ${e.message}")
    } catch (e: Exception) {
        println("Caught general error: ${e.message}")
    } finally {
        println("Cleanup here")
    }
    
    val number = "42"
    val parsedInt: Int? = try {
        number.toInt()
    } catch (e: NumberFormatException) {
        println("Failed to parse")
        null
    }
    println("Parsed: $parsedInt")
    
    try {
        validateEmail("invalid-email")
    } catch (e: InvalidEmailException) {
        println("Custom error caught: ${e.message}")
    }
}