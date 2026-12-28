package main

import (
	"fmt"
	"nodewatch/internal/version"
)

func main() {
	fmt.Printf("NodeWatch Agent v%s\n", version.Version)
}
