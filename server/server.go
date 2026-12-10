package main

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
)

var minipodSocketFile string = "/tmp/minpd.sock"

type request struct {
	File    string `json:"filepath"`
	PodName string `json:"pod_name"`
}

type resp struct {
	Message string `json:"msg"`
	PodName string `json:"pod_name"`
}

type List struct {
	Name   string `json:"name"`
	Total  int    `json:"total"`
	Ready  int    `json:"ready"`
	Status string `json:"status"`
}

type listPods struct {
	Pods map[string]List `json:"pods"`
}

func main() {
	os.RemoveAll(minipodSocketFile)
	socket, err := net.Listen("unix", minipodSocketFile)
	if err != nil {
		fmt.Fprint(os.Stdout, err.Error())
		os.Exit(1)
	}

	http.HandleFunc("/pods/create", createRequests)
	http.HandleFunc("/pods/list", listRequests)
	http.HandleFunc("/pods/delete/", deleteRequests)

	fmt.Println("Server starting...")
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

	if req.File == "" {
		http.Error(w, "Filepath is not given", http.StatusBadRequest)
		return
	}

	pod, err := readYAMLManifest(req.File)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err = pod.Pods[0].runPauseContainer(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	podName, err := pod.Pods[0].createContainer()
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusOK)
	// can return pod.Name
	res := &resp{Message: "Pod created successully", PodName: podName}
	json.NewEncoder(w).Encode(&res)
}

func listRequests(w http.ResponseWriter, r *http.Request) {
	//call create container here
}

func deleteRequests(w http.ResponseWriter, r *http.Request) {
	var req request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

}
