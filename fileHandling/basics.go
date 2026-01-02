package filehandling

import (
	"fmt"
	"os"
)

func Basics() {

	file, err := os.Create("data.txt")
	if err != nil {
		fmt.Println(err)
	}
	defer file.Close()
	file.WriteString("Hello GO!\n")
	data := []byte("Welcome to GO")
	file.Write(data)

	file2, err := os.Open("data.txt")
	if err != nil {
		fmt.Println(err)
	}

	defer file2.Close()

	buffer := make([]byte, 100)
	n, err := file.Read(buffer)
	fmt.Println(string(buffer[:n]))

	file3, err2 := os.OpenFile("data.txt", os.O_APPEND|os.O_WRONLY|os.O_CREATE, 1234)
	if err2 != nil {
		return
	}
	defer file3.Close()
	file.WriteString("\nNew line Added\n")
	data1, err2 := os.ReadFile("data.txt")
	if err2 != nil {
		fmt.Println(err2)
		return
	}
	fmt.Println(string(data1))
}
