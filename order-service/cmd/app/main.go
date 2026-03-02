package main

import (
	"order-service/config"
	"order-service/internal/app"

	_ "github.com/joho/godotenv/autoload"
)

func main() {
	cfg := config.MustLoad()

	application := app.New(cfg)

	application.DB.MustRun()
	application.KV.MustRun()
	go application.GRPCServer.MustRun()

	application.WaitForShutdown()
}
