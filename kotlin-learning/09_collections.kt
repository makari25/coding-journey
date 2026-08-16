fun main() {
    val readOnlyList: List<String> = listOf("A", "B", "C")
    val mutableList: MutableList<String> = mutableListOf("A", "B")
    mutableList.add("C")
    mutableList.remove("A")
    println("First: ${readOnlyList[0]}")
    println("Contains B: ${"B" in readOnlyList}")
    
    val array = arrayOf(1, 2, 3)
    
    val set = setOf(1, 2, 2, 3, 3)
    println("Set size: ${set.size}")
    val mutableSet = mutableSetOf("A", "B")
    mutableSet.add("A")
    
    val readOnlyMap: Map<String, Int> = mapOf("Alice" to 25, "Bob" to 30)
    val mutableMap = mutableMapOf("A" to 1, "B" to 2)
    mutableMap["C"] = 3
    mutableMap.remove("A")
    println("Bob's age: ${readOnlyMap["Bob"]}")
    println("Unknown: ${readOnlyMap["Unknown"]}")
    println("Unknown: ${readOnlyMap.getOrDefault("Unknown", 0)}")
    
    val numbers = listOf(1, 2, 3, 4, 5, 6)
    val doubled = numbers.map { it * 2 }
    println("Doubled: $doubled")
    
    val evens = numbers.filter { it % 2 == 0 }
    println("Evens: $evens")
    
    val firstEven = numbers.find { it % 2 == 0 }
    println("First even: $firstEven")
    
    val words = listOf("apple", "banana", "cherry", "apricot")
    val grouped = words.groupBy { it.first() }
    println("Grouped: $grouped")
}