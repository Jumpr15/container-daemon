package daemon

import (
	"container-daemon/config"

	"github.com/Jumpr15/clet/containerlet"

	"maps"
	"log"
	"errors"
	"fmt"
)

type ContainerState struct {
	config.ImageName 
	config.EnvMap

	config.ContainerNum
}

// implements a method to expose channels from which network requests are piped through
type NetworkServer interface {
	SetupAndConnectMethod() // should call master 
	GetChan() chan string
} 

type CDaemon struct {

	ContainerletList []*containerlet.Containerlet
	ContainerState

	ReqChan chan any
}

// throw errs as they occur
func (d *CDaemon) ContainerNumHandler(NewContainerNum config.ContainerNum) (error) {
	if NewContainerNum == d.ContainerNum {
			log.Println("No change to containernum")
			return nil
	}

	// check for valid image name (case from 0 -> x containers without imagename)
	if d.ImageName == "" {
		return errors.New("Missing ImageName")
	}

	if d.EnvMap == nil {
		return errors.New("Missing EnvMap")
	}

	if NewContainerNum > d.ContainerNum {
		// appropriately spin up and wait for container to come online

		containerDiff := NewContainerNum - d.ContainerNum
		for range(containerDiff) {
			clet, err := d.NewContainerlet()
			if err != nil {
				return err
			}
			d.ContainerletList = append(d.ContainerletList, clet)
			log.Println(d.ContainerletList)
		}

		// maybe change local containers state
		// send requests via network client to alert master of new container
	}

	if NewContainerNum < d.ContainerNum {
		// appropriately destroy and wait for container to shut down

		containerDiff := d.ContainerNum - NewContainerNum 
		for range(containerDiff) {
			lastClet := d.ContainerletList[len(d.ContainerletList) - 1]
			// how to deal with unsuccessful shutdowns??? => may leave hanging containers
			err := lastClet.StopAndRemove()
			if err != nil {
				return fmt.Errorf("Error Stopping and Deleting Containerlet: %s", err)
			}
			d.ContainerletList = d.ContainerletList[:len(d.ContainerletList)-1]

			log.Println("Containerlet Shutdown")
		}

		// maybe change local containers state
		// send requests via network client to alert master of removed container
	}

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

func (d *CDaemon) EnvMapHandler(NewEnvMap config.EnvMap) (error) {
	if maps.Equal(NewEnvMap, d.EnvMap) {
		log.Println("No change to EnvMap")
	} else {
		log.Println("Changed EnvMap")
		d.EnvMap = NewEnvMap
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
		case config.EnvMap:
			err := d.EnvMapHandler(val_typed)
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
		ContainerState: ContainerState{},
	}
	return &daemon
}