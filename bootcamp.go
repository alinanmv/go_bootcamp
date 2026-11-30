package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"example/note/note"
)

func main() {
	title, content, err := noteInputs()
	if err != nil {
		fmt.Println(err)
		return
	}

	userNote, err := note.New(title, content)
	if err != nil {
		fmt.Println(err)
		return
	}

	userNote.Display()

	err = userNote.Save()

	if err != nil {
		fmt.Println("saving failed")
		return
	}

	fmt.Println("saving the note succeeded")
}

func noteInputs() (string, string, error) {
	title, err := getUserInput("Note title: ")
	if err != nil {
		return "", "", err
	}

	content, err := getUserInput("Note content: ")
	if err != nil {
		return "", "", err
	}

	return title, content, nil
}

func getUserInput(prompt string) (string, error) {
	fmt.Print(prompt)

	reader := bufio.NewReader(os.Stdin)

	text, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}

	text = strings.TrimSuffix(text, "\n")
	text = strings.TrimSuffix(text, "\r")
	return text, err
}
