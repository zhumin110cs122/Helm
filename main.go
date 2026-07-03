package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("Helm Atomic Rollback Test")
	fmt.Println("Run: helm upgrade --atomic --timeout 30s my-release ./chart")
	os.Exit(0)
}
