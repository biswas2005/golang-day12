package filehandling

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func Set2() {

	file, err := os.Create("names.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	names := []string{"Akash", "Abhi", "Vishal", "Mujamil"}
	for _, name := range names {
		_, err := file.WriteString(name + "\n")
		if err != nil {
			log.Fatal(err)
		}
	}
	readFile, err := os.Open("names.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer readFile.Close()
	lineCount := 0
	wordCount := 0
	scanner := bufio.NewScanner(readFile)
	for scanner.Scan() {
		lineCount++
		line := scanner.Text()
		fmt.Println(line)
		strings.Fields(line)
		wordCount += len(line)
	}
	fmt.Println("Line Count:", lineCount)

	fmt.Println("Word Count:", wordCount)

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}
