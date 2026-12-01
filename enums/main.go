package main

import (
	"fmt"
	"example.com/enums/utils"
)

type logLevel int

const (
	levelTrace logLevel = iota
	levelDebug
	levelInfo
	levelWarning
	levelError
)

var levelNames = []string{"Trace", "Debug", "Info", "Warning", "Error"}

func (l logLevel) String() string {

	if l < levelTrace || l > levelError {
		return "Unknown"
	}

	return levelNames[l]

}

func printLog(l logLevel) {
	fmt.Println(l.String())
}

func main() {
	utils.RunPayroll()
}


//C-style loop

func cStyleLoop() {
	for i := 0; i <= 5; i++ {
		fmt.Println(i)
	}
}

// While loop style

func whileStyleLoop() {
	var k = 0;
	for k < 5 {
		fmt.Println(k)
		k++
	}
}

// infinite Loop

func infiniteStyleLoop() {
	var k = 0;
	for {
		if k > 5 {
			break
		}
		fmt.Println(k)
		k++
	}
}

// slice/map loop

func sliceStyleLoop() {
	array := []string{"Go", "Python", "Javascript"}
	access := map[string]bool{
		"jane": true,
		"john": false,
	}

	for index, value := range array {
		fmt.Println(index, value)
	}

	if hasAccess, ok := access["jane"]; ok && hasAccess {
		fmt.Println("Has access")
	} else {
		fmt.Println("Access denied")
	}
}

func switchStmts(i any) {

	switch v := i.(type) {
	case int:
		println(v, "is integer")
	case string:
		println(v, "is string")
	case bool:
		println(v, "is boolean")
	case float64:
		println(v, "is float")
	default:
		println(v, "is unknown")
	}
}
