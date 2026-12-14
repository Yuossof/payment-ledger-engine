package main

import (
	"context"
	"fmt"

	"github.com/Yuossof/internal/config"
	"github.com/Yuossof/internal/infra/db"
	"github.com/Yuossof/internal/pkg/token"
	"github.com/Yuossof/internal/server"
)

func main() {

	cfg := config.Load()

	ctx := context.Background()

	pool, err := db.NewConnection(ctx, cfg.DatabaseURL)
	if err != nil {
		fmt.Println(err)
	}

	tokens, err := token.NewManager(cfg.JWTSecret)
	if err != nil {
		fmt.Println(err)
	}

	dependencies, err := server.NewDependencies(cfg, pool, tokens)
	if err != nil {
		fmt.Println(err)
	}

	server := server.New(cfg, dependencies, tokens)
	err = server.Start()
	if err != nil {
		panic("failed to start the server")
	}
}
