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

type ListPods struct {
	Pods []List `json:"pods"`
}

type activePod struct {
	pods []*PodSpec
}

func main() {

	srv := &activePod{
		pods: make([]*PodSpec, 0),
	}
	os.RemoveAll(minipodSocketFile)
	socket, err := net.Listen("unix", minipodSocketFile)
	if err != nil {
		fmt.Fprint(os.Stdout, err.Error())
		os.Exit(1)
	}

	http.HandleFunc("/pods/create", srv.createRequests)
	http.HandleFunc("/pods/list", srv.listRequests)
	http.HandleFunc("/pods/delete/", srv.deleteRequests)

	fmt.Println("Server starting...")
	if err := http.Serve(socket, nil); err != nil {
		fmt.Fprint(os.Stderr, err.Error())
		os.Exit(1)
	}
}

func (p *activePod) createRequests(w http.ResponseWriter, r *http.Request) {
	var req request

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.File == "" {
		http.Error(w, "Filepath is not given", http.StatusBadRequest)
		return
	}

	pd, err := readYAMLManifest(req.File)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err = pd.runPauseContainer(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	podName, err := pd.createContainer()
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	p.pods = append(p.pods, pd)

	w.WriteHeader(http.StatusOK)
	res := &resp{Message: "Pod created successully", PodName: podName}
	if err := json.NewEncoder(w).Encode(&res); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// Lists the pods and the associated number of the running containers with it
func (p *activePod) listRequests(w http.ResponseWriter, r *http.Request) {
	var list List
	var l ListPods

	for i := range p.pods {
		list.Name = p.pods[i].Name
		list.Total = len(p.pods[i].ContainerSpec)
		r := 0
		for j := range p.pods[i].ContainerSpec {
			if p.pods[i].ContainerSpec[j].up == true {
				r++
			}
		}
		list.Ready = r
		list.Status = "up"

		l.Pods = append(l.Pods, list)
	}

	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(&l); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (p *activePod) deleteRequests(w http.ResponseWriter, r *http.Request) {
	var req request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	for i := range p.pods {
		if p.pods[i].Name == req.PodName {
			podName, err := p.pods[i].deleteContainer()
			if err != nil {
				http.Error(w, err.Error(), http.StatusNotFound)
				return
			}
			p.pods = append(p.pods[:i], p.pods[i+1:]...)
			w.WriteHeader(http.StatusOK)
			res := &resp{Message: "Pod deleted successully", PodName: podName}
			json.NewEncoder(w).Encode(&res)
			return
		}
	}
	http.Error(w, "the pod does not exist", http.StatusNotFound)
}
