package main

import (
	"container-daemon/types"

	"fmt"
	"log"
	"flag"
	"encoding/json"
	"strconv"
	"net/http"
)

type HTTPServer struct {
	MasterAddress string
	ListenerPort int
	ReqChan chan any
}

func (s *HTTPServer) SetupListeners() {
	// num containers
	http.HandleFunc("/containerNum", func(w http.ResponseWriter, r *http.Request) {
		var num types.ContainerNum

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
	http.HandleFunc("/containerConfig", func(w http.ResponseWriter, r *http.Request) {
		var config types.ContainerConfig 

		err := json.NewDecoder(r.Body).Decode(&config)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		log.Println(config)

		// pass to channel
		s.ReqChan <- config
	})

	// health check
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		log.Println("heartbeat!!!")
	})

	log.Fatal(http.ListenAndServe(fmt.Sprintf("localhost:" + strconv.Itoa(s.ListenerPort)), nil)) 

}

func (s *HTTPServer) SetupAndConnectMethod() {
	// http call with s.masterAddr
	// create channel to pipe requests into
	// sets up all http handlers
	return 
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

// implements a method to expose channels from which network requests are piped through
type NetworkInterface interface {
	SetupAndConnectMethod() // should call master 
	GetChan() chan string
} 

// startup HTTP Listener Services
func main() {
	masterAddress := *(flag.String("masterAddress", "localhost:8000", "ip of master machine"))

	flag.Parse()

	reqChan := make(chan any)
	server := NewHTTPServer(masterAddress, reqChan)


	server.SetupListeners() 
}