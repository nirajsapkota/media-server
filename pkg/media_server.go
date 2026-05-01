package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
)

type MediaServer struct {
	movieService *MovieService
}

func NewMediaServer(
	movieService *MovieService,
) *MediaServer {
	return &MediaServer{
		movieService: movieService,
	}
}

func (s *MediaServer) Start(
	ctx context.Context,
) error {
	if err := s.initCache(ctx); err != nil {
		return err
	}

	if err := s.initServer(); err != nil {
		return err
	}
	return nil
}

func (s *MediaServer) initCache(
	ctx context.Context,
) error {
	slog.Info("initialising library")
	if err := s.movieService.Init(ctx); err != nil {
		return err
	}
	return nil
}

func (s *MediaServer) initServer() error {
	slog.Info("starting server")
	s.createHandlers()

	if err := http.ListenAndServe(":8080", nil); err != nil {
		return err
	}
	return nil
}

func (s *MediaServer) createHandlers() {
	http.HandleFunc("/movie", s.getMovies)
	http.HandleFunc("/movie/{id}", s.getMovieByID)
	http.HandleFunc("/movie/{id}/stream", s.stream)
	http.HandleFunc("/movie/{id}/stream.m3u8", s.hlsStream)
	http.HandleFunc("/movie/{id}/stream.m3u8/", s.hlsStream)
	http.HandleFunc("/movie/{id}/stream.m3u8/{segment}", s.hlsSegment)
	http.HandleFunc("/movie/{id}/{segment}", s.hlsSegment)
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

func (s *MediaServer) stream(
	w http.ResponseWriter,
	req *http.Request,
) {
	id, err := strconv.ParseInt(req.PathValue("id"), 10, 32)
	if err != nil {
		sendErrorResponse(w, err)
	}

	cmd, err := s.movieService.GetStreamCmd(req.Context(), int32(id))
	if err != nil {
		sendErrorResponse(w, err)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		sendErrorResponse(w, err)
	}

	w.Header().Set("Content-Type", "video/mp4")
	cmd.Start()
	io.Copy(w, stdout)
	cmd.Wait()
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
