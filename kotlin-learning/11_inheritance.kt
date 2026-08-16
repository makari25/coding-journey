open class Animal(val name: String) {
    open fun sound() {
        println("$name makes a sound")
    }
}

class Dog(name: String, val breed: String) : Animal(name) {
    override fun sound() {
        println("$name ($breed) barks!")
    }
}

interface Clickable {
    fun click()
    fun showOff() = println("I'm clickable!")
}

interface Focusable {
    fun showOff() = println("I'm focusable!")
}

class Button : Clickable, Focusable {
    override fun click() {
        println("Button clicked")
    }
    override fun showOff() {
        super<Clickable>.showOff()
        super<Focusable>.showOff()
        println("I'm a button!")
    }
}

abstract class Shape(val name: String) {
    abstract fun area(): Double
    fun describe() = println("$name has area ${area()}")
}

class Circle(val radius: Double) : Shape("Circle") {
    override fun area(): Double = Math.PI * radius * radius
}

fun main() {
    val dog = Dog("Rex", "German Shepherd")
    dog.sound()
    
    val button = Button()
    button.click()
    button.showOff()
    
    val circle = Circle(5.0)
    circle.describe()
}