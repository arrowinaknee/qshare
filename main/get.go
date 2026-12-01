package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

type GetCmd struct {
	Url  string `arg:""`
	Path string `arg:"" type:"path"`
}

func (c *GetCmd) Run() error {
	fmt.Printf("Fetch file from %s to %s", c.Url, c.Path)

	resp, err := http.Get(c.Url)
	if err != nil {
		return fmt.Errorf("Could not get file: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Could not get file: response status %d", resp.StatusCode)
	}

	out, err := os.Create(c.Path)
	if err != nil {
		return fmt.Errorf("Could not open %s: %w", c.Path, err)
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return fmt.Errorf("Could not write %s: %w", c.Path, err)
	}

	return nil
}
