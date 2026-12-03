#r "nuget: Microsoft.Data.Sqlite"

open Microsoft.Data.Sqlite

let conn = new SqliteConnection("Data Source=students.db")
conn.Open()

let exec sql =
    let cmd = conn.CreateCommand()
    cmd.CommandText <- sql
    cmd.ExecuteNonQuery() |> ignore

let showStudents label =
    printfn "\n--- %s ---" label
    let cmd = conn.CreateCommand()
    cmd.CommandText <- "SELECT Id, Name, Marks FROM Students"
    use reader = cmd.ExecuteReader()
    while reader.Read() do
        printfn "Id: %d | Name: %s | Marks: %d" (reader.GetInt32(0)) (reader.GetString(1)) (reader.GetInt32(2))

exec "DROP TABLE IF EXISTS Students"
exec "CREATE TABLE Students (Id INT PRIMARY KEY, Name TEXT, Marks INT)"

exec "INSERT INTO Students VALUES (1, 'Harsh', 85)"
exec "INSERT INTO Students VALUES (2, 'Adit', 78)"
showStudents "After Create"

showStudents "Read Students"

exec "UPDATE Students SET Marks = 92 WHERE Id = 1"
showStudents "After Update"

exec "DELETE FROM Students WHERE Id = 2"
showStudents "After Delete"

conn.Close()
