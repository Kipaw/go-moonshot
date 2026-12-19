package app

import (
	"moonshot/config"

	"github.com/rs/zerolog/log"
)

func RunServer() {
	cfg := config.NewConfig()
	_, err := cfg.ConnectionPostgres()
	if err != nil {
		log.Fatal().Err(err).Msg("gagal konek database")
	}

	log.Info().Msg("konek database berhasil")
}
