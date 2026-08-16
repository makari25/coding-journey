data class Person(var name: String, var age: Int = 0, var city: String = "")

fun main() {
    val name: String? = "Kotlin"
    name?.let {
        println("Name length: ${it.length}")
    }
    
    val person1 = Person("Alice").apply {
        age = 25
        city = "NYC"
    }
    println(person1)
    
    val numbers = mutableListOf(1, 2, 3)
        .also {
            println("Initial list: $it")
        }
        .also {
            it.add(4)
        }
    println("Final list: $numbers")
    
    val person2 = Person("Bob", 30, "LA")
    with(person2) {
        println(name)
        println(age)
        println(city)
    }
    
    val person3 = Person("Charlie")
    val result = person3.run {
        age = 40
        city = "Chicago"
        "Name is $name and age is $age"
    }
    println(result)
}