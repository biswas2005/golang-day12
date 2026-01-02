package miniProject

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

func addNote() {

	file, err := os.OpenFile("notes.txt", os.O_APPEND|os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	reader := bufio.NewReader(os.Stdin)
	reader.ReadString('\n')
	fmt.Println("Enter your Note:")
	notes, _ := reader.ReadString('\n')

	timeStamp := time.Now().Format("2006-01-02 15:04:05")
	file.WriteString(timeStamp + "-" + strings.TrimSpace(notes) + "\n")
	fmt.Println("Note Saved.")
}

func viewNote() {

	data, err := os.ReadFile("notes.txt")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Your Notes...")
	fmt.Println(string(data))
}

func MiniNotepad() {
	for {
		fmt.Println("<WELCOME>")
		fmt.Println("1.Write Note")
		fmt.Println("2.View Note")
		fmt.Println("3.Exit")
		fmt.Println("Choose an option:")

		var choice int
		fmt.Scan(&choice)

		switch choice {
		case 1:
			addNote()
		case 2:
			viewNote()
		case 3:
			fmt.Println("GoodBye....")
			return
		default:
			fmt.Println("Invalid Choice")
		}
	}
}
