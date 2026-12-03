type Shape() =
    abstract Area : unit -> float
    default _.Area() = 0.0

type Circle(r: float) =
    inherit Shape()
    override _.Area() = 3.14 * r * r

type Rectangle(l: float, w: float) =
    inherit Shape()
    override _.Area() = l * w

let s1: Shape = Shape()
let s2: Shape = Circle(5.0)
let s3: Shape = Rectangle(4.0, 6.0)

printfn "Shape Area: %.2f" (s1.Area())
printfn "Circle Area: %.2f" (s2.Area())
printfn "Rectangle Area: %.2f" (s3.Area())
