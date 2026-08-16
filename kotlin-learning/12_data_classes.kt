data class User(val id: Int, val name: String, val email: String)

fun main() {
    val user1 = User(1, "Alice", "alice@test.com")
    val user2 = User(1, "Alice", "alice@test.com")
    
    println(user1 == user2)
    println(user1 === user2)
    println(user1)
    
    val user4 = user1.copy(name = "Alice Smith", email = "alice.smith@test.com")
    println(user4)
    println(user1)
    
    val (id, name, email) = user1
    println("Destructured: $id, $name, $email")
    
    val users = listOf(user1, user4)
    for ((userId, userName, _) in users) {
        println("ID: $userId, Name: $userName")
    }
}