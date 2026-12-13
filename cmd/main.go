package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
)

var minipodSocketFile string = "/tmp/minpd.sock"

var urlCreate string = "http://unix/pods/create"
var urlList string = "http://unix/pods/list"
var urlDelete string = "http://unix/pods/delete/"

type request struct {
	File    string `json:"filepath"`
	PodName string `json:"pod_name"`
}

type response struct {
	Message string `json:"msg"`
}

type List struct {
	Name   string `json:"name"`
	Total  int    `json:"total"`
	Ready  int    `json:"ready"`
	Status string `json:"status"`
}

type listPods struct {
	Pods []List `json:"pods"`
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, "usage: minctl <create|list|delete>\n")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "create":
		if os.Args[2] != "--file" {
			fmt.Fprint(os.Stdout, "usage: minipod create --file <filepath>\n")
			os.Exit(1)
		}

		filepath := os.Args[3]
		r := &request{File: filepath}
		message, err := sendContainerJSON(r, "create")
		if err != nil {
			printError(err)
			os.Exit(1)
		}
		fmt.Fprint(os.Stdout, message, "\n")

	case "list":
		if len(os.Args) > 2 {
			fmt.Fprint(os.Stdout, "usage: minipod list\n")
			os.Exit(1)
		}
		l, err := sendListJson()
		if err != nil {
			printError(err)
			os.Exit(1)
		}
		fmt.Fprintf(os.Stdout, "NAME\t\tREADY\t\tSTATUS\n")
		for i := range l.Pods {
			fmt.Fprintf(os.Stdout, "%s\t\t%d/%d\t\t%s\n", l.Pods[i].Name, l.Pods[i].Ready, l.Pods[i].Total, l.Pods[i].Status)
		}

	case "delete":
		if len(os.Args) < 2 {
			fmt.Fprint(os.Stderr, "usage: minipod delete <pod-name>\n")
			os.Exit(1)
		}
		podName := os.Args[2]
		r := &request{PodName: podName}
		message, err := sendContainerJSON(r, "delete")
		if err != nil {
			printError(err)
			os.Exit(1)
		}
		fmt.Fprint(os.Stdout, message, "\n")
	}
}

var client = &http.Client{
	Transport: &http.Transport{
		DialContext: func(ctx context.Context, network string, addr string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, "unix", minipodSocketFile)
		},
	},
}

func printError(err error) {
	fmt.Fprintf(os.Stderr, "Err:%s", err.Error())
}

func sendContainerJSON(req *request, funcType string) (string, error) {

	jsonData, err := json.Marshal(req)
	if err != nil {
		return "", err
	}

	var url string
	switch funcType {
	case "create":
		url = urlCreate
	case "delete":
		url = urlDelete
	}

	reqMade, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}

	reqMade.Header.Set("Content-Type", "application/json")
	reqMade.Header.Set("Accept", "application/json")

	respMade, err := client.Do(reqMade)
	if err != nil {
		return "", err
	}
	defer respMade.Body.Close()

	var resp response

	buf, err := io.ReadAll(respMade.Body)
	if err != nil {
		return "", err
	}
	if respMade.StatusCode != http.StatusOK {
		return "", errors.New(string(buf))
	}

	if err := json.Unmarshal(buf, &resp); err != nil {
		return "", errors.New(err.Error())
	}

	return resp.Message, nil
}

func sendListJson() (listPods, error) {

	reqMade, err := http.NewRequest(http.MethodGet, urlList, nil)
	if err != nil {
		return listPods{}, err
	}

	reqMade.Header.Set("Accept", "application/json")

	respMade, err := client.Do(reqMade)
	if err != nil {
		return listPods{}, err
	}
	defer respMade.Body.Close()

	var resp listPods

	buf, err := io.ReadAll(respMade.Body)
	if err != nil {
		return listPods{}, err
	}
	if respMade.StatusCode != http.StatusOK {
		return listPods{}, errors.New(string(buf))
	}

	if err := json.Unmarshal(buf, &resp); err != nil {
		return listPods{}, errors.New(err.Error())
	}

	return resp, nil
}
