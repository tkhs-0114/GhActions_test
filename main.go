package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("Hello, World!")
	fmt.Println("ENV: ", os.Getenv("STAGE"))
}
