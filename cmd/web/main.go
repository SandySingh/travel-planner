package main

import (
	"flag"
	"net/http"
	"os"

	"github.com/rs/zerolog"
)

type application struct {
	logger *zerolog.Logger
}

func main() {
	logger := zerolog.New(os.Stderr).With().Caller().Timestamp().Logger()
	logger.Info().Msg("Starting travel planner web application")

	addr := flag.String("addr", ":4000", "HTTP network address")
	flag.Parse()

	app := &application{
		logger: &logger,
	}

	logger.Info().Str("addr", *addr).Msg("Starting server")

	err := http.ListenAndServe(*addr, app.routes())
	if err != nil {
		logger.Fatal().Err(err).Msg("Failed to start server")
	}
}
