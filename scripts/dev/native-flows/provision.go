package main

import (
	"fmt"
	"os"

	"github.com/askxuan/common/identity"
)

func main() {
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	hashed, err := identity.HashPassword(string(data))
	if err != nil {
		panic(err)
	}
	fmt.Print(hashed)
}
