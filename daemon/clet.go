package daemon

import (
	"github.com/Jumpr15/clet/config"
	"github.com/Jumpr15/clet/containerlet"
	"github.com/Jumpr15/clet/mobyClient"

	"context"
	"errors"
	mathRand "math/rand"
	textRand "crypto/rand"
	"log"
)

// homogenous containers => all same except for port
func (d *CDaemon) NewContainerlet() (*containerlet.Containerlet, error) {
	// implement containerName later
	containerName := textRand.Text()

	// implement dynamic envMap later
	envMap := map[string]any{
		"PORT": 80,
	} 

	// implement dynamic portConfig later
	// everything but hostport and containerName is hard coded for now
	max := 9000
	min := 8000
	hostPort := mathRand.Intn((max - min) + min)

	portConfig := config.NewPortConfig("127.0.0.1", uint16(hostPort), 80, "tcp")

	// implement custom ctx handling/options later
	ctx := context.Background()

	mobyClient, err := mobyClient.New(ctx)
	if err != nil {
		return nil, errors.New("Encountered error when creating moby api client")
	}

	errorChan := make(chan(error))
	containerConfig := config.NewContainerConfig(string(d.ImageName), containerName, envMap, portConfig)

	clet := containerlet.New(containerConfig, mobyClient, errorChan)
 	// need to pull image before creating

	clet.CreateAndListen()
	
	log.Printf("New Containerlet started: Listening on port %d | Container name: %s", hostPort, containerName)

	return clet, nil
}