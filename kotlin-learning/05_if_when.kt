fun main() {
    val age = 20
    val status = if (age >= 18) "Adult" else "Minor"
    println(status)
    
    val grade = 85
    val result = if (grade >= 90) {
        "A"
    } else if (grade >= 80) {
        "B"
    } else {
        "F"
    }
    println("Grade: $result")
    
    val day = "Monday"
    when (day) {
        "Monday", "Tuesday", "Wednesday", "Thursday", "Friday" -> println("Weekday")
        "Saturday", "Sunday" -> println("Weekend")
        else -> println("Invalid day")
    }
    
    val month = 4
    val season = when (month) {
        in 3..5 -> "Spring"
        in 6..8 -> "Summer"
        in 9..11 -> "Autumn"
        in 12..12, in 1..2 -> "Winter"
        else -> "Unknown"
    }
    println("Season: $season")
    
    val temperature = 30
    when {
        temperature < 0 -> println("Freezing")
        temperature < 20 -> println("Cold")
        temperature < 30 -> println("Warm")
        else -> println("Hot")
    }
    
    val obj: Any = "Hello"
    when (obj) {
        is Int -> println("Integer: $obj")
        is String -> println("String length: ${obj.length}")
        is Boolean -> if (obj) println("True") else println("False")
    }
}