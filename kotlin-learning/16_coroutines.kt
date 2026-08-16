import java.util.concurrent.CompletableFuture
import java.util.concurrent.Executors

fun main() {
    println("Main start")
    
    val executor = Executors.newFixedThreadPool(2)
    
    val future = CompletableFuture.supplyAsync({
        Thread.sleep(1000)
        42
    }, executor)
    
    println("Waiting for result...")
    val result = future.get()
    println("Got result: $result")
    
    executor.shutdown()
    println("Done!")
}