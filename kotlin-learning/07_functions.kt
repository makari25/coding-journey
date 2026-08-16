fun main() {
    val sum = add(5, 3)
    println("Sum: $sum")
    
    val mul = multiply(4, 5)
    println("Mul: $mul")
    
    createUser("Alice", 25)
    createUser(age = 30, name = "Bob")
    createUser("Charlie")
    
    val double: (Int) -> Int = { x -> x * 2 }
    println("Double 5: ${double(5)}")
    
    val triple: (Int) -> Int = { it * 3 }
    println("Triple 5: ${triple(5)}")
    
    val numbers = listOf(1, 2, 3, 4)
    val evens = numbers.filter { it % 2 == 0 }
    println("Evens: $evens")
}

fun add(a: Int, b: Int): Int {
    return a + b
}

fun multiply(a: Int, b: Int): Int = a * b

fun createUser(name: String, age: Int = 18) {
    println("Created user $name, age $age")
}