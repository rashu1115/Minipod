package main

import (
	"fmt"
	"os"
)

var url string = "http://localhost"

type req struct {
	File    string `json:"file"`
	PodName string `json:"pod_name"`
}

func main() {
	switch os.Args[1] {
	case "create":
		if os.Args[2] != "--file" {
			fmt.Fprint(os.Stdout, "usage: minipod create --file <filename>")
			os.Exit(1)
		}

		filepath := os.Args[2]
		r := &req{File: filepath}
		sendJSON(r)
	case "list":
		fmt.Fprint(os.Stdout, "usage: minipod list")
	case "delete":
		fmt.Fprint(os.Stdout, "usage: minipod delete <pod-name>")
	}
}

func sendJSON(r *req) {
	if r.File == "" {

	}
}
