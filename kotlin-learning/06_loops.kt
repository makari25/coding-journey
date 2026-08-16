fun main() {
    for (i in 1..5) {
        print("$i ")
    }
    println()
    
    for (i in 0 until 5) {
        print("$i ")
    }
    println()
    
    for (i in 0..10 step 2) {
        print("$i ")
    }
    println()
    
    for (i in 5 downTo 1) {
        print("$i ")
    }
    println()
    
    val languages = listOf("Kotlin", "Java", "Python")
    for (lang in languages) {
        println(lang)
    }
    
    for ((index, value) in languages.withIndex()) {
        println("$index: $value")
    }
    
    val map = mapOf("a" to 1, "b" to 2)
    for ((key, value) in map) {
        println("$key -> $value")
    }
    
    var x = 5
    while (x > 0) {
        print("$x ")
        x--
    }
    println()
    
    var y = 0
    do {
        y++
        print("$y ")
    } while (y < 5)
    println()
    
    for (i in 1..10) {
        if (i % 2 == 0) continue
        if (i > 7) break
        print("$i ")
    }
    println()
    
    outer@ for (i in 1..3) {
        for (j in 1..3) {
            if (i == 2 && j == 2) break@outer
            print("($i,$j) ")
        }
    }
}