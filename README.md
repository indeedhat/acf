# Steam ACF/VDF file parser

A simple parser library to generate an AST from a steam `.acf` or `.vdf` file

## Usage
```go
// parse your file
ast, err := acf.ParseFile(FilePath)
if err != nil {
    log.Fatal(err)
}

// Find a node by key
ast.Find("AppState", "appid")

// Find a strinG by key
// this will return the string representation of the node
// in the case of a string this will be the literal value
// for a map you will get the acf representation:

ast.FindString("AppState", "appid")
// outputs: 1391110

ast.FindString("AppState", "InstalledDepots")
// outputs:
// {
//     "1391111"
//     {
//         "manifest"  "7982283169184995105"
//         "size"      "677401998"
//     }
// }
```

## Running the example
```console
cd example
go build .
./example
```
