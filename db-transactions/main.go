package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"example.com/db-transactions/db"
	"example.com/db-transactions/model"
)

func main() {
	db.InitDB()
	createUserFromPrompt()
}

func createUserFromPrompt() {
	var user model.User
	var values = []string{"name", "email", "password", "avatar"}
	reader := bufio.NewReader(os.Stdin) // use in place of fmt.Scan to read full line

	// fields := []struct {
	// 	label string
	// 	dest  *string
	// }{
	// 	{"name", &user.Name},
	// 	{"email", &user.Email},
	// 	{"password", &user.Password},
	// 	{"avatar", &user.Avatar},
	// }
	// for _, field := range fields {
	// 	fmt.Printf("Enter %s: ", field.label)
	// 	line, err := reader.ReadString('\n')
	// 	if err != nil {
	// 		return
	// 	}
	// 	*field.dest = strings.TrimSpace(line)
	// }

	for _, value := range values {
		fmt.Printf("Enter %s: ", value)
		line, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimSpace(line)

		switch value {
		case "email":
			user.Email = line
		case "password":
			user.Password = line
		case "name":
			user.Name = line
		case "avatar":
			user.Avatar = line
		default:
			return
		}
	}

	id, err := user.CreateUser()

	if err != nil {
		fmt.Println(err)
		return
	}

	user.ID = id

	userVal, err := json.Marshal(user)

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(string(userVal))

}
