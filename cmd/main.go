package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
)

var urlCreate string = "http://localhost/pods/create"
var urlList string = "http://localhost/pods/list"
var urlDelete string = "http://localhost/pods/delete/"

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

var client = &http.Client{}

func sendJSON(r *req) error {
	jsonData, err := json.Marshal(r)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, urlCreate, bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}

	buf, err := io.ReadAll(req.Body)
	body := string(buf)

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return errors.New(body)
	}

	return nil
}
