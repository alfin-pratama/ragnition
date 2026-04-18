package server

import (
	"context"
	"log"
	"ragpilot/container"
	"ragpilot/server/http"

	"golang.org/x/sync/errgroup"
)

func StartServer() {
	ctx := context.Background()
	g, ctx := errgroup.WithContext(ctx)
	presenter, startUpSession := container.New()

	startUpSession.LogInfo("Starting Fiber Server.....")
	http.StartServer(ctx, presenter)

	if err := g.Wait(); err != nil && err != context.Canceled {
		log.Fatal(err)
	}
	log.Println("Everything closed safely.")
}
