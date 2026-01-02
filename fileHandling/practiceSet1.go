package filehandling

import (
	"fmt"
	"os"
)

func Set1() {
	file, err := os.Create("Hello.txt")
	if err != nil {
		fmt.Println(err)
	}
	defer file.Close()
	file.WriteString("Hello, GO file handling")

	os.OpenFile("Hello.txt", os.O_APPEND|os.O_RDONLY|os.O_CREATE, 1234)
	file.WriteString("\nLearning GO is fun")
	data, err := os.ReadFile("Hello.txt")
	fmt.Println(string(data))

	if _, err := os.Stat("data.txt"); err == nil {
		fmt.Println("File exist.")
		return
	}
	fmt.Println("File does not exist.")
}
