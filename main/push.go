package main

import (
	"fmt"
	"net/http"
	"os"
)

type PushCmd struct {
	Url  string `arg:""`
	Path string `arg:"" type:"path"`
}

func (c *PushCmd) Run() error {
	file, err := os.Open(c.Path)
	if err != nil {
		return fmt.Errorf("Could not open '%s': %w", c.Path, err)
	}
	defer file.Close()

	resp, err := http.Post(c.Url, "text", file)
	if err != nil {
		return fmt.Errorf("Could not send '%s': %w", c.Path, err)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Could not send '%s': error code %d", c.Path, resp.StatusCode)
	}

	return nil
}
