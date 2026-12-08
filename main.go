package main

import (
	"container-daemon/daemon/server"
	"container-daemon/daemon"

	"flag"

)

// startup HTTP Listener Services
func main() {
	masterAddress := *(flag.String("masterAddress", "localhost:8000", "ip of master machine"))

	flag.Parse()

	reqChan := make(chan any)
	server := server.NewHTTPServer(masterAddress, reqChan)
	cdaemon := daemon.New(reqChan)
	go cdaemon.HandleRequests()

	server.SetupListeners() 
}