package main

import (
	"fmt"
)

func main() {
	fmt.Println("Hello World")

	r := setupRouter()
	r.Run(":8080")
}
