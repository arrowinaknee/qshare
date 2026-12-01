package main

import "fmt"

type GetCmd struct {
	Url  string `arg:""`
	Path string `arg:"" type:"path"`
}

func (c *GetCmd) Run() error {
	fmt.Printf("Fetch file from %s to %s", c.Url, c.Path)
	return nil
}
