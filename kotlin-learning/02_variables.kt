const val MAX_USERS = 100
const val APP_NAME = "MyApp"

fun main() {
    val name: String = "Alice"
    var age: Int = 25
    
    age = 26
    
    val city = "New York"       
    val population = 8000000    
    val gpa = 3.5              
    
    println("$city has $population people.")
    println("App: $APP_NAME, Max: $MAX_USERS")
}
//kotlinc 02_variables.kt -include-runtime -d variables.jar && java -jar variables.jar