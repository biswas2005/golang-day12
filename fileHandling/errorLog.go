package filehandling

import (
	"log"
	"os"
)

func ErrorLog() {

	logFile, err := os.OpenFile("errors.log", os.O_APPEND|os.O_WRONLY|os.O_CREATE, 9876)
	if err != nil {
		log.Fatal(err)
	}
	defer logFile.Close()

	errorLogger := log.New(logFile, "ERROR:", log.Ldate|log.Ltime|log.Lshortfile)

	simulatedError := doSomething()
	if simulatedError != nil {
		errorLogger.Println(simulatedError)
	}
}

func doSomething() error {
	return os.ErrNotExist
}
