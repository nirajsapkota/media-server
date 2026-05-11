package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"github.com/joho/godotenv"
	service "nsapkota.dev/media-server/internal"
)

func main() {
	ctx := context.Background()
	dotenv()

	movieDirectory := getMovieDirectory()
	mediaServer, err := service.CreateProductionMediaServer(ctx, movieDirectory)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Server is listening on :8080")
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

func getMovieDirectory() string {
	var movieDirectory string
	flag.StringVar(&movieDirectory, "movie-directory", "", "The directory to load movies from")
	flag.Parse()
	return movieDirectory
}
