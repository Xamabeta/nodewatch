package main

import (
	"fmt"
	"nodewatch/internal/version"
)

func main() {
	fmt.Printf("NodeWatch Server v%s\n", version.Version)
}
