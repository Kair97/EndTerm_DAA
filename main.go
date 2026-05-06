package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Enter \"1\"")
		return
	}

	args := os.Args[1]

	if args == "1" {
		RunTaskManagement()
	} else if args == "2" {
		RunMap()
	} else {
		fmt.Println("Enter \"1\"")
		return
	}

}
