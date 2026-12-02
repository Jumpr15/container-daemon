package daemon

import (
	"container-daemon/types"

	"log"
)

type ContainerConfig struct {
	types.ImageName 
	types.ContainerNum
}

type CDaemon struct {
	
	ReqChan chan any
}

func New(reqChan chan any) (*CDaemon) {
	daemon := CDaemon{
		ReqChan: reqChan,
	}
	return &daemon
}

func (d *CDaemon) HandleRequests() {
	for {
		val := <- d.ReqChan
		switch val.(type) { // now do cases
		case types.ContainerNum:
			log.Println("its a containernum(int)")
		case types.ImageName:
			log.Println("its a imagename(string)")
		default:
			log.Println("unknown type")
		}
		log.Println(val)

	}
}