package main

import (
	"fmt"
	"net/http"
	"os"
)

type ShareCmd struct {
	Port uint16 `short:"p"`
	File string `arg:"" type:"path"`
}

func (c *ShareCmd) Run() error {
	if c.Port == 0 {
		c.Port = defaultPort
	}

	stat, err := os.Stat(c.File)
	if err != nil {
		return fmt.Errorf("Cannot open '%s': %w", c.File, err)
	} else if stat.IsDir() {
		return fmt.Errorf("'%s' is a directory", c.File)
	}
	fmt.Printf("Share file %s via port %d", c.File, c.Port)

	http.ListenAndServe(fmt.Sprintf("0.0.0.0:%d", c.Port), c)

	return nil
}

func (c *ShareCmd) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, c.File)
}
