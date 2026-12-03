// (1) Non-nullable (String) vs Nullable (String?)
var name: String = "Harsh"
// name = null   // Compile-time error: Null cannot be a value of a non-null type String

var nickname: String? = "Harshu"
println("Name: $name, Nickname: $nickname")

nickname = null
println("Nullable assigned null: $nickname")

// (2) Safe call operator (?.)
println("Length with safe call: ${nickname?.length}")

// (3) Elvis operator (?:)
val display = nickname ?: "Guest"
println("With Elvis operator: $display")

// (4) Force-unwrap (!!) with try-catch
try {
    println(nickname!!.length)
} catch (e: NullPointerException) {
    println("Caught NullPointerException from !! operator")
}
