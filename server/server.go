package main

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
)

type request struct {
	File string `json:"filepath"`
}

func main() {
	socket, err := net.Listen("unix", minipodSocketFile)
	if err != nil {
		fmt.Fprint(os.Stdout, err.Error())
		os.Exit(1)
	}

	http.HandleFunc("/pods/create", createRequests)
	http.HandleFunc("/pods/list", listRequests)
	http.HandleFunc("/pods/delete/", deleteRequests)

	if err := http.Serve(socket, nil); err != nil {
		fmt.Fprint(os.Stderr, err.Error())
		os.Exit(1)
	}
}

func createRequests(w http.ResponseWriter, r *http.Request) {
	var req request

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	pod, err := readYAMLManifest(req.File)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err = pod.runPauseContainer(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err = pod.createContainer(); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
}

func listRequests(w http.ResponseWriter, r *http.Request) {
	//call create container here
}

func deleteRequests(w http.ResponseWriter, r *http.Request) {
	//call create container here
}
