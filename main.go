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
	fmt.Println("YOUTUBE_KEY: ", os.Getenv("YOUTUBE_KEY"))

}
