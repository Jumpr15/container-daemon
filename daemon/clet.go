package daemon

import (
	"github.com/Jumpr15/clet/containerlet"
	"github.com/Jumpr15/clet/mobyClient"
	"github.com/Jumpr15/clet/config"

	"context"
	"errors"
)

func (d *CDaemon) NewContainerlet() (error) {
	// implement containerName later
	containerName := "conatinername"

	// implement dynamic envMap later
	envMap := map[string]any{
		"PORT": 80,
	} 

	// implement dynamic portConfig later
	portConfig := config.NewPortConfig("127.0.0.1", 8090, 80, "tcp")

	// implement custom ctx handling/options later
	ctx := context.Background()

	mobyClient, err := mobyClient.New(ctx)
	if err != nil {
		return errors.New("Encountered error when creating moby api client")
	}

	errorChan := make(chan(error))
	containerConfig := config.NewContainerConfig(string(d.ImageName), containerName, envMap, portConfig)

	clet := containerlet.New(containerConfig, mobyClient, errorChan)
 	// need to pull image before creating

	clet.CreateAndListen()
	
	return nil
}