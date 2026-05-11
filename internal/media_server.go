package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"nsapkota.dev/media-server/internal/movie"
)

type MediaServer struct {
	movieService *movie.MovieService
}

func NewMediaServer(
	movieService *movie.MovieService,
) *MediaServer {
	return &MediaServer{
		movieService: movieService,
	}
}

func (s *MediaServer) Start(
	ctx context.Context,
) error {
	s.createHandlers()
	return s.startServer()
}

func (s *MediaServer) createHandlers() {
	http.HandleFunc("/movie", s.getMovies)
	http.HandleFunc("/movie/{id}", s.getMovieByID)
	http.HandleFunc("/movie/{id}/stream.m3u8", s.hlsStream)
	http.HandleFunc("/movie/{id}/stream.m3u8/", s.hlsStream)
	http.HandleFunc("/movie/{id}/stream.m3u8/{segment}", s.hlsSegment)
	http.HandleFunc("/movie/{id}/{segment}", s.hlsSegment)
}

func (s *MediaServer) startServer() error {
	if err := http.ListenAndServe(":8080", nil); err != nil {
		return err
	}
	return nil
}

func (s *MediaServer) getMovies(
	w http.ResponseWriter,
	req *http.Request,
) {
	movies, err := s.movieService.GetMovies(req.Context())
	if err != nil {
		sendErrorResponse(w, err)
	}

	sendResponse(w, movies)
}

func (s *MediaServer) getMovieByID(
	w http.ResponseWriter,
	req *http.Request,
) {
	if req.PathValue("id") == "" {
		sendErrorResponse(w, errors.New("missing query param 'id'"))
	}

	id, err := strconv.ParseInt(req.PathValue("id"), 10, 32)
	if err != nil {
		sendErrorResponse(w, err)
	}

	movie, err := s.movieService.GetMovieByID(req.Context(), int32(id))
	if err != nil {
		sendErrorResponse(w, err)
	}

	sendResponse(w, movie)
}

func (s *MediaServer) hlsStream(
	w http.ResponseWriter,
	req *http.Request,
) {
	id, err := strconv.ParseInt(req.PathValue("id"), 10, 32)
	if err != nil {
		sendErrorResponse(w, err)
	}

	file, err := s.movieService.StartHLS(req.Context(), int32(id))
	if err != nil {
		sendErrorResponse(w, err)
	}

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
	http.ServeFile(w, req, file)
}

func (s *MediaServer) hlsSegment(
	w http.ResponseWriter,
	req *http.Request,
) {
	id, err := strconv.ParseInt(req.PathValue("id"), 10, 32)
	if err != nil {
		sendErrorResponse(w, err)
	}

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "video/mp2tj")
	http.ServeFile(w, req, s.movieService.GetHLSSegment(
		req.Context(),
		int32(id),
		req.PathValue("segment"),
	))
}

func sendResponse(
	w http.ResponseWriter,
	response any,
) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(response); err != nil {
		sendErrorResponse(w, err)
	}
}

func sendErrorResponse(
	w http.ResponseWriter,
	err error,
) {
	fmt.Fprintf(w, "%s", err.Error())
}
