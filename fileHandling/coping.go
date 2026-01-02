package filehandling

import (
	"fmt"
	"io"
	"log"
	"os"
)

func Copy() {

	scrcFile, err := os.Open("data.txt")
	if err != nil {
		log.Fatal(err)
	}

	destFile, err := os.Create("Hello.txt")
	if err != nil {
		log.Fatal(err)
	}

	copied, err := io.Copy(destFile, scrcFile)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Copied %d bytes from Source file to Destination file", copied)
}
