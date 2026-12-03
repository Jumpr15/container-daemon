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
	Containerlet
	ContainerConfig

	ReqChan chan any
}

func New(reqChan chan any) (*CDaemon) {
	daemon := CDaemon{
		ReqChan: reqChan,
		ContainerConfig: ContainerConfig{},
	}
	return &daemon
}

func (d *CDaemon) HandleRequests() {
	for {
		val := <- d.ReqChan
		switch val_typed := val.(type) { // val_typed is the correctly switch typed val
		case types.ContainerNum:
			if val == d.ContainerNum {
				log.Println("no change")
			} else {
				log.Println("changed containernum")
				d.ContainerNum = val_typed
			}
		case types.ImageName:
			log.Println("its a imagename(string)")
		default:
			log.Println("unknown type")
		}
	}
}