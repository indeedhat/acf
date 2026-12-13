package main

import (
	"fmt"
	"log"

	"github.com/indeedhat/acf"
)

const FilePath = "./fixture.acf"
const formatStr = `
App ID: %s
Name: %s
Instal Dir: %s
`

func main() {
	// load from file
	ast, err := acf.ParseFile(FilePath)
	if err != nil {
		log.Fatal(err)
	}

	// find nodes in the ast
	fmt.Printf(formatStr,
		ast.FindString("AppState", "appid"),
		ast.FindString("AppState", "name"),
		ast.FindString("AppState", "installdir"),
	)
}
