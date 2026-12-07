package main

import (
	"fmt"
	"os"
)

func main() {
	switch os.Args[1] {
	case "create":
		if os.Args[2] != "--file" {
			fmt.Fprint(os.Stdout, "usage: minipod create --file <filename>")
			os.Exit(1)
		}

		filepath := os.Args[2]
		return filepath
	case "list":
		fmt.Fprint(os.Stdout, "usage: minipod list")
	case "delete":
		fmt.Fprint(os.Stdout, "usage: minipod delete <pod-name>")
	}
}
