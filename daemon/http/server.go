package server

import (
	"container-daemon/config"

	"net/http"
	"log"
	"fmt"
	"strconv"
	"encoding/json"

)

type HTTPServer struct {
	MasterAddress string
	ListenerPort int
	ReqChan chan any
}

func (s *HTTPServer) SetupListeners() {
	// num containers
	http.HandleFunc("/containerNum", func(w http.ResponseWriter, r *http.Request) {
		var num config.ContainerNum

		err := json.NewDecoder(r.Body).Decode(&num)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		log.Println(num)
		
		// pass to channel
		s.ReqChan <- num
	})

	// set container config
	http.HandleFunc("/imageName", func(w http.ResponseWriter, r *http.Request) {
		var name config.ImageName

		err := json.NewDecoder(r.Body).Decode(&name)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		log.Println(name)

		// pass to channel
		s.ReqChan <- name
	})

	http.HandleFunc("/envMap", func(w http.ResponseWriter, r *http.Request) {
		var envMap config.EnvMap

		err := json.NewDecoder(r.Body).Decode(&envMap)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

	log.Println(envMap)

	// pass to channel
	s.ReqChan <- envMap
	})

	// set env map

	// health check
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		log.Println("heartbeat!!!")
	})

	log.Fatal(http.ListenAndServe(fmt.Sprintf("localhost: %s", strconv.Itoa(s.ListenerPort)), nil)) 

}

func (s *HTTPServer) SetupAndConnectMethod() {
	// http call with s.masterAddr
	// create channel to pipe requests into
	// sets up all http handlers
}

func (s *HTTPServer) GetChan() (chan any) {
	return s.ReqChan
}

func NewHTTPServer(masterAddress string, reqChan chan any) (*HTTPServer) {
	s := HTTPServer{
		MasterAddress: masterAddress,
		ListenerPort: 8070,
		ReqChan: reqChan,
	}
	return &s
}
