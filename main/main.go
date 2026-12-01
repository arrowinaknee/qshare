package main

import (
	"github.com/alecthomas/kong"
)

const defaultPort = 20767

var cli struct {
	Get   GetCmd   `cmd:"" help:"Get a file shared by a specified remote"`
	Share ShareCmd `cmd:"" help:"Share a file to get it on a remote"`
}

func main() {
	ctx := kong.Parse(&cli)
	err := ctx.Run()
	ctx.FatalIfErrorf(err)
}
