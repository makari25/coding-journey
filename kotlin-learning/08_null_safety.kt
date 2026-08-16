fun main() {
    var name: String? = "Kotlin"
    println("Length: ${name?.length}")
    
    name = null
    println("Length: ${name?.length}")
    
    val finalName: String = name ?: "Unknown Guest"
    println("Hello, $finalName")
    
    val input: Any = "Hello"
    if (input is String) {
        println("String length: ${input.length}")
    }
    
    var text: String? = "Nullable text"
    if (text != null) {
        println(text.uppercase())
    }
    
    val email: String? = "user@example.com"
    email?.let {
        println("Sending email to $it")
        println("Length: ${it.length}")
    }
    
    val nullEmail: String? = null
    nullEmail?.let {
        println("This won't print")
    }
}