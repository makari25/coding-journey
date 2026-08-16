fun main() {
    val myInt: Int = 42
    val myLong: Long = 9999999999
    val myFloat: Float = 3.14f
    val myDouble: Double = 3.14159
    val isKotlinFun: Boolean = true
    val letter: Char = 'A'
    
    val numInt = 10
    val numLong: Long = numInt.toLong()
    
    val str = "Hello"
    println(str.uppercase())
    println(str[0])
    
    var name: String = "John"
    
    var nullableName: String? = "John"
    nullableName = null
    println(nullableName?.length)
    
    val finalName: String = nullableName ?: "Unknown"
    println("Name: $finalName")
}