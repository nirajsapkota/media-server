# media-server

A Go service for indexing a local movie library, enriching metadata with TMDB, and serving HLS playback.

## Features

- Indexes movies from a local directory structure
- Enriches movie metadata from TMDB
- Caches TMDB responses locally
- Serves HLS playlists and segments over HTTP

## Requirements

- Go `1.26.2`
- `ffmpeg`
- `task`
- `TMDB_API_READ_TOKEN` in `.env`

## Quick Start

Run the server against a local movie directory:

```bash
MOVIE_DIRECTORY=/path/to/movies task run
```

The server listens on `:8080`.


## API

- `GET /movie` returns all indexed movies
- `GET /movie/{id}` returns a single movie
- `GET /movie/{id}/stream.m3u8` starts or serves an HLS playlist
- `GET /movie/{id}/stream.m3u8/{segment}` serves an HLS segment

## Development

```bash
task
```

Runs the test suite.

## Notes

- Movie metadata is fetched from TMDB and cached locally.
- HLS output is written under `.tmp/hls/`.
