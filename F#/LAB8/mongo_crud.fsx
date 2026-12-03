#r "nuget: MongoDB.Driver"

open MongoDB.Driver

[<CLIMutable>]
type Student = { Id: int; Name: string; Marks: int }

let client = new MongoClient("mongodb+srv://harshpanchal12326_db_user:VHq5KVBQkGgDLRQE@cluster0.2j4xuiq.mongodb.net/?compressors=zlib")
let col = client.GetDatabase("Lab8DB").GetCollection<Student>("students")

let showStudents label =
    printfn "\n--- %s ---" label
    let list = col.Find(Builders<Student>.Filter.Empty).ToList()
    for s in list do
        printfn "Id: %d | Name: %s | Marks: %d" s.Id s.Name s.Marks

col.DeleteMany(Builders<Student>.Filter.Empty) |> ignore

col.InsertOne({ Id = 1; Name = "Harsh"; Marks = 85 })
col.InsertOne({ Id = 2; Name = "Adit"; Marks = 78 })
showStudents "After Create"

showStudents "Read Students"

col.UpdateOne(Builders<Student>.Filter.Eq("Id", 1), Builders<Student>.Update.Set("Marks", 92)) |> ignore
showStudents "After Update"

col.DeleteOne(Builders<Student>.Filter.Eq("Id", 2)) |> ignore
showStudents "After Delete"
