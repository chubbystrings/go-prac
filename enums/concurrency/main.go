package main

import (
	"fmt"
	"sync"
	"time"
)

type User struct {
	name string
}

var userChan = make(chan User)

func sayHello(delay time.Duration, name string, wg *sync.WaitGroup) {
	defer wg.Done()
	time.Sleep(delay)
	userChan <- User{
		name: fmt.Sprintf("%s", name),
	}
}


func main() {
	// totalJobs := 5
	var wg sync.WaitGroup
	wg.Add(1)

	// for i := 0; i < totalJobs; i++ {
	// 	wg.Add(1)
	// 	go sayHello(time.Second, fmt.Sprintf("JOB %d\n", i), &wg)
	// }

	go sayHello(time.Second, "Emeka", &wg)

	user := <- userChan

	fmt.Println(user)
	fmt.Println(userChan)
	wg.Wait()
}