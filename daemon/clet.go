package daemon

import (
	"github.com/Jumpr15/clet/config"
	"github.com/Jumpr15/clet/containerlet"
	"github.com/Jumpr15/clet/mobyClient"

	"context"
	mathRand "math/rand"
	textRand "crypto/rand"
	"log"
	"fmt"
)

// homogenous containers => all same except for port
func (d *CDaemon) NewContainerlet() (*containerlet.Containerlet, error) {
	// implement containerName later
	containerName := textRand.Text()

	// implement dynamic portConfig later
	// everything but hostport and containerName is hard coded for now
	max := 9000
	min := 5000
	// later implement checking if port is in use
	hostPort := mathRand.Intn((max - min)) + min

	portConfig := config.NewPortConfig("127.0.0.1", uint16(hostPort), 80, "tcp")

	// implement custom ctx handling/options later
	ctx := context.Background()

	mobyClient, err := mobyClient.New(ctx)
	if err != nil {
		return nil, fmt.Errorf("Encountered error when creating moby api client: %s", err)
	}

	errorChan := make(chan(error))
	containerConfig := config.NewContainerConfig(string(d.ImageName), containerName, d.EnvMap, portConfig)

	clet := containerlet.New(containerConfig, mobyClient, errorChan)
 	// need to pull image before creating

	err = clet.CreateAndListen()
	if err != nil {
		return nil, err
	}
	
	log.Printf("New Containerlet started: Listening on port %d | Container name: %s", hostPort, containerName)

	return clet, nil
}