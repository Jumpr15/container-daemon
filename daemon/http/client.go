package server // change package name to reflect dir better 

import (
	"log"
	"net/http"
)

// migrate interface to daemon.go later
type NetworkClient interface {

}

type HTTPClient struct {
	Client http.Client

}

func (c *HTTPClient) SendRequest(MasterAddress string) (error) {
	req_method := "POST"
	req, err := http.NewRequest(req_method, MasterAddress, nil) // set nil => io.Reader for body
	if err != nil {
		return err
	}
	resp, err := c.Client.Do(req)

	log.Println(resp)

	return nil
}

func NewHTTPClient(MasterAddress string) (*HTTPClient) {
	client := http.Client{}
	c := HTTPClient{
		Client: client,
	}
	return &c
}

