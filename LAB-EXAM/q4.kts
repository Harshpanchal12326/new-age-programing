data class Product(val name: String, val price: Double)

val products = listOf(
    Product("Pen", 20.0),
    Product("Book", 150.0),
    Product("Bag", 600.0),
    Product("Bottle", 120.0)
)

val above100 = products.filter { it.price > 100 }.map { it.name }
println("Costing more than 100: $above100")

val sortedNames = products.sortedBy { it.price }.map { it.name }
println("Sorted by price: $sortedNames")

val total = products.sumOf { it.price }
val mostExpensive = products.maxByOrNull { it.price }?.name
println("Total price: $total")
println("Most expensive: $mostExpensive")

val discount = { p: Double -> p * 0.9 }
val discountedPrices = products.map { discount(it.price) }
println("Discounted prices: $discountedPrices")
