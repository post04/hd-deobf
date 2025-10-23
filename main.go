package main

import (
	"log"
	"os"

	"github.com/post04/hd-deobf/deobfuscator"
)

func main() {
	// first file
	firstFile, err := os.ReadFile("./original/UUID1.js")
	if err != nil {
		log.Fatalf("Failed to read first file: %v", err)
	}
	deobfuscated, err := deobfuscator.Deobfuscate(string(firstFile))
	if err != nil {
		log.Fatalf("Failed to deobfuscate first file: %v", err)
	}
	os.WriteFile("./out/UUID1.js", []byte(deobfuscated), 0644)
	// // second file
	// secondFile, err := os.ReadFile("./original/UUID2.js")
	// if err != nil {
	// 	log.Fatalf("Failed to read second file: %v", err)
	// }
	//deobfuscated1, err := deobfuscator.Deobfuscate(string(secondFile))
	// if err != nil {
	// 	log.Fatalf("Failed to deobfuscate second file: %v", err)
	// }
	// os.WriteFile("./out/UUID2.js", []byte(deobfuscated1), 0644)
}
