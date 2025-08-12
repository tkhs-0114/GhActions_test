package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("Hello, World!")
	fmt.Println("TASK_TYPE: ", os.Getenv("TASK_TYPE"))
	fmt.Println("AWS_DEFAULT_REGION: ", os.Getenv("AWS_DEFAULT_REGION"))
	fmt.Println("AWS_REGION: ", os.Getenv("AWS_REGION"))
	fmt.Println("RELEASE_STAGE: ", os.Getenv("RELEASE_STAGE"))
	str := os.Getenv("YOUTUBE_KEY")
	for _, c := range str {
		fmt.Print(string(c), "!")
	}
	fmt.Println()

}
