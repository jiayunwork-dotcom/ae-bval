package main

import (
	"context"
	"fmt"
	"os"

	"ae-bval/internal/cli"
	"ae-bval/internal/server"
)

func main() {
	if len(os.Args) < 2 {
		runServe()
		return
	}
	if os.Args[1] == "serve" {
		runServe()
		return
	}
	app := cli.NewApp()
	ctx := context.Background()
	os.Exit(app.Run(ctx, os.Args[1:]))
}

func runServe() {
	addr := ":8080"
	fmt.Fprintf(os.Stdout, "ae-bval server listening on %s\n", addr)
	if err := server.ListenAndServe(server.Config{Addr: addr}); err != nil {
		fmt.Fprintf(os.Stderr, "server error: %v\n", err)
		os.Exit(1)
	}
}
