package main

import (
	"context"
	"os"
	"os/signal"

	"github.com/Nexus-Labs-254/Tabibu-Server/cmd"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	cmd.Run(ctx)
}
