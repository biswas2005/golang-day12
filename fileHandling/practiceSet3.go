package filehandling

import (
	"fmt"
	"log"
	"os"
)

func Set3() {

	fileName := "names.txt"

	info, err := os.Stat(fileName)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("File Name:", info.Name())
	fmt.Println("File Size:", info.Size())
	fmt.Println("Last Modified:", info.ModTime())

	entries, err := os.ReadDir(".")
	if err != nil {
		log.Fatal(err)
	}
	for _, entry := range entries {
		fmt.Println(entry.Name())
	}

}
