class Person(val name: String, var age: Int) {
    init {
        require(age >= 0) { "Age cannot be negative" }
        println("Person created: $name")
    }
    constructor(name: String) : this(name, 0) {
        println("Secondary constructor used")
    }
    fun greet() {
        println("Hi, I'm $name and I'm $age years old.")
    }
}

object DatabaseConfig {
    val url = "jdbc:postgresql://localhost/mydb"
    val maxConnections = 10
    fun connect() {
        println("Connecting to $url...")
    }
}

class User(val name: String) {
    companion object {
        fun create(name: String): User {
            return User(name)
        }
        const val MAX_USERS = 100
    }
    fun printRole() {
        println("$name is a user. Max allowed: $MAX_USERS")
    }
}

fun main() {
    val p1 = Person("Alice", 25)
    val p2 = Person("Bob")
    p1.greet()
    p1.age = 26
    
    DatabaseConfig.connect()
    println("Max conn: ${DatabaseConfig.maxConnections}")
    
    val user = User.create("Admin")
    user.printRole()
}