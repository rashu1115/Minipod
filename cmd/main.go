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

type request struct {
	File    string `json:"filepath"`
	PodName string `json:"pod_name"`
}

type response struct {
	Message string `json:"msg"`
}

func main() {
	switch os.Args[1] {
	case "create":
		if os.Args[2] != "--file" {
			fmt.Fprint(os.Stdout, "usage: minipod create --file <filename>\n")
			os.Exit(1)
		}

		filepath := os.Args[2]
		r := &request{File: filepath}
		if err := sendJSON(r); err != nil {
			printError(err)
		}
	case "list":
		fmt.Fprint(os.Stdout, "usage: minipod list\n")
	case "delete":
		fmt.Fprint(os.Stdout, "usage: minipod delete <pod-name>\n")
	}
}

var client = &http.Client{}

func printError(err error) {
	fmt.Fprintf(os.Stderr, "Err:%s", err.Error())
}

func sendJSON(req *request) error {
	jsonData, err := json.Marshal(req)
	if err != nil {
		return err
	}
	reqMade, err := http.NewRequest(http.MethodPost, urlCreate, bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}

	reqMade.Header.Set("Content-Type", "application/json")
	reqMade.Header.Set("Accept", "application/json")

	respMade, err := client.Do(reqMade)
	if err != nil {
		return err
	}

	var resp response

	buf, err := io.ReadAll(respMade.Body)
	if respMade.StatusCode != http.StatusOK {
		return errors.New(string(buf))
	}

	defer respMade.Body.Close()

	if err := json.Unmarshal(buf, &resp); err != nil {
		return errors.New(err.Error())
	}

	return nil
}
