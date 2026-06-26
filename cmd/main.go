package main

import (
	"haddibangaam/internal/config"
	"haddibangaam/internal/server"
)

func main() {
	cfg := config.LoadEnv()
	db := config.ConnectDatabase(cfg)
	server.Start(db ,cfg)
}
