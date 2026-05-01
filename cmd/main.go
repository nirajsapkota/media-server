package main

import (
	"context"
	"log"

	"github.com/joho/godotenv"
	service "nsapkota.dev/media-server/pkg"
)

func main() {
	ctx := context.Background()
	dotenv()

	opts := getCLIOpts()
	mediaServer, err := service.CreateProductionMediaServer(opts.MediaConfig)
	if err != nil {
		log.Fatal(err)
	}

	if err := mediaServer.Start(ctx); err != nil {
		log.Fatal(err)
	}
}

func dotenv() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal(err)
	}
}

func getCLIOpts() *service.CLIOptions {
	opts, err := service.NewCLIParser().Parse()
	if err != nil {
		log.Fatal(err)
	}
	return opts
}
