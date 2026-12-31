// Prints the SHA-256 of a file, the same way on every system.
package main

import (
	"crypto/sha256"
	"fmt"
	"log"
	"os"
)

func main() {
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%x\n", sha256.Sum256(data))
}
