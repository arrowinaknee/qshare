package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
)

type ReceiveCmd struct {
	Port int    `short:"p"`
	Path string `arg:"" type:"path"`

	srv *http.Server
}

func (c *ReceiveCmd) Run() error {
	if c.Port == 0 {
		c.Port = defaultPort
	}

	stat, err := os.Stat(c.Path)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("Could not open '%s': %w", c.Path, err)
	}
	if stat != nil && stat.IsDir() {
		return fmt.Errorf("'%s' is a directory", c.Path)
	}

	c.srv = &http.Server{
		Addr:    fmt.Sprintf("0.0.0.0:%d", c.Port),
		Handler: c,
	}

	err = c.srv.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("Server error: %w", err)
	}
	return nil
}

func (c *ReceiveCmd) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	file, err := os.Create(c.Path)
	if err != nil {
		fmt.Printf("Could not create '%s': %e", c.Path, err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	defer file.Close()

	_, err = io.Copy(file, r.Body)
	if err != nil {
		fmt.Printf("Could not write '%s': %e", c.Path, err)
	} else {
		go func() { c.srv.Shutdown(r.Context()) }()
	}
}
