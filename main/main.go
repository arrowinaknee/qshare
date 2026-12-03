package main

import (
	"github.com/alecthomas/kong"
)

const defaultPort = 20767

var cli struct {
	Get     GetCmd     `cmd:"" help:"Get a file shared by the specified remote"`
	Push    PushCmd    `cmd:"" help:"Send a file to the specified receiving remote"`
	Receive ReceiveCmd `cmd:"" help:"Receive a file from a remote"`
	Share   ShareCmd   `cmd:"" help:"Share a file to get it on a remote"`
}

func main() {
	ctx := kong.Parse(&cli)
	err := ctx.Run()
	ctx.FatalIfErrorf(err)
}
