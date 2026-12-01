package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"example.com/note/note"
)


type saver interface {
	Save() error
}

func main() {
	title, content := getNoteData()

	userNote, err := note.New(title, content)

	if err != nil {
		fmt.Println(err)
		return
	}

	userNote.Display()
	err = saveData(userNote)

	if err != nil {
		fmt.Println("Saving the note failed.")
		return
	}

	fmt.Println("Saving the note succeeded!")
}

func saveData(data saver) error {
	err := data.Save()

	if err != nil {
		fmt.Println("Unable to save")
		return err
	}

	return nil
}

func getNoteData() (string, string) {
	title := getUserInput("Note title:")
	content := getUserInput("Note content:")

	return title, content
}

func getUserInput(prompt string) string {
	fmt.Printf("%v ", prompt)

	reader := bufio.NewReader(os.Stdin)

	text, err := reader.ReadString('\n')

	if err != nil {
		return ""
	}

	text = strings.TrimSuffix(text, "\n")
	text = strings.TrimSuffix(text, "\r")

	return text
}

func printSomething(value any) {
	switch value.(type) {
	case int:
		fmt.Println("is integer")
	case float64:
		fmt.Println("is flaot")
	case string:
		fmt.Println("is string")
	}
}
