package daemon

import (
	"container-daemon/config"

	"log"
	"errors"
)

type Containerlet struct {
	// empty placeholder struct
}

type ContainerConfig struct {
	config.ImageName 
	config.ContainerNum
}

// implements a method to expose channels from which network requests are piped through
type NetworkServer interface {
	SetupAndConnectMethod() // should call master 
	GetChan() chan string
} 

type CDaemon struct {

	ContainerletList map[string]Containerlet
	ContainerConfig

	ReqChan chan any
}

// throw errs as they occur
func (d *CDaemon) ContainerNumHandler(NewContainerNum config.ContainerNum) (error) {
	log.Println("Changed Containernum")
	if NewContainerNum == d.ContainerNum {
			log.Println("No change to containernum")
			return nil
	}

	// check for valid image name (case from 0 -> x containers without imagename)
	if d.ImageName == "" {
		return errors.New("Missing ImageName")
	}

	if NewContainerNum > d.ContainerNum {
		// appropriately spin up and wait for container to come online

		containerDiff := NewContainerNum - d.ContainerNum
		for range(containerDiff) {
			log.Println("New Containerlet started")
		}

		// maybe change local containers state
		// send requests via network client to alert master of new container
	}

	if NewContainerNum < d.ContainerNum {
		// appropriately destroy and wait for container to shut down

		containerDiff := d.ContainerNum - NewContainerNum 
		for range(containerDiff) {
			log.Println("Containerlet Shutdown")
		}

		// maybe change local containers state
		// send requests via network client to alert master of removed container
	}

	log.Println("Changed Containernum")
	d.ContainerNum = NewContainerNum
	return nil
}

// throw errs as they occur
func (d *CDaemon) ImageNameHandler(NewImageName config.ImageName) (error) {
	if NewImageName == d.ImageName {
		log.Println("No change to imagename")
	} else {
		log.Println("Changed ImageName")
		d.ImageName = NewImageName
	}
	return nil
}

func (d *CDaemon) HandleRequests() {
	for {
		val := <- d.ReqChan
		switch val_typed := val.(type) { // val_typed is the correctly switch typed val
		case config.ContainerNum:
			err := d.ContainerNumHandler(val_typed)
			if err != nil {
				log.Fatal(err)
			}

		case config.ImageName:
			err := d.ImageNameHandler(val_typed)
			if err != nil {
				log.Fatal(err)
			}
		default:
			log.Println("unknown type")
		}
	}
}

func New(reqChan chan any) (*CDaemon) {
	daemon := CDaemon{
		ReqChan: reqChan,
		ContainerConfig: ContainerConfig{},
	}
	return &daemon
}