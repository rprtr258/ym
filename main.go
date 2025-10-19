package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/rprtr258/ym/internal/cli"
)

func main() {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGPIPE)
	go func() { // ignore signal: broken pipe
		<-ch
		os.Exit(0)
	}()

	if err := cli.Root.ExecuteContext(context.Background()); err != nil {
		log.Fatal(err.Error())
	}
}
