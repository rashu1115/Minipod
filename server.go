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

	// for {
	// 	conn, err := socket.Accept()
	// 	if err != nil {
	// 		fmt.Fprint(os.Stdout, err.Error())
	// 		os.Exit(1)
	// 	}

	// 	defer conn.Close()

	// 	buf := make([]byte, 4096)
	// 	n, err := conn.Read(buf)
	// 	if n == 0 {
	// 		fmt.Fprintf(os.Stdout, "No data received from %v", conn.LocalAddr().String())
	// 		os.Exit(1)
	// 	}
	// 	if err != nil {
	// 		fmt.Fprint(os.Stdout, err.Error())
	// 		os.Exit(1)
	// 	}
	// }

	http.HandleFunc("/pods/create", createRequests)
	http.HandleFunc("/pods/list", listRequests)
	http.HandleFunc("/pods/delete/{pod_name}", deleteRequests)

	if err := http.Serve(socket, nil); err != nil {
		fmt.Fprint(os.Stderr, err.Error())
		os.Exit(1)
	}
}

func createRequests(w http.ResponseWriter, r *http.Request) {
	var req request

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}

	pod, err := readYAMLManifest(req.File)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}

	if err = pod.runPauseContainer(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}

	if err = pod.createContainer(); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
	}
}

func listRequests(w http.ResponseWriter, r *http.Request) {
	//call create container here
}

func deleteRequests(w http.ResponseWriter, r *http.Request) {
	//call create container here
}
