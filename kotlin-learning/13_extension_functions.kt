fun String.addExclamation(): String {
    return this + "!"
}

fun Int.isEven(): Boolean = this % 2 == 0

class Car(val brand: String)
fun Car.describe(): String = "This is a $brand"

fun main() {
    val greeting = "Hello"
    println(greeting.addExclamation())
    println("Kotlin".addExclamation().uppercase())
    
    println("Is 4 even? ${4.isEven()}")
    println("Is 7 even? ${7.isEven()}")
    
    val myCar = Car("Toyota")
    println(myCar.describe())
}