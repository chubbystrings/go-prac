package files

import (
	"fmt"
	"log"
	"os"
)



func ReadWriteFile () {
	var filepath = "./files/examples.txt"
	file, err := os.Create(filepath)

	if err != nil {
		fmt.Println("Error", err.Error())
		return
	}

	defer file.Close()

	_, err = file.WriteString("Hello world")

	if err != nil {
		log.Fatal(err)
		return
	}

}
