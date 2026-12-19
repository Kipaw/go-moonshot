package app

import (
	"fmt"

	"moonshot/config"
	"moonshot/lib/auth"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/rs/zerolog/log"
)

func RunServer() {
	cfg := config.NewConfig()

	_, err := cfg.ConnectionPostgres()
	if err != nil {
		log.Fatal().Err(err).Msg("gagal konek database")
	}

	// Cloudflare R2
	awsCfg := cfg.LoadAwsConfig()
	r2Client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(
			fmt.Sprintf("https://%s.r2.cloudflarestorage.com", cfg.R2.AccountID),
		)
	})
	_ = r2Client // sementara

	// JWT
	jwtService := auth.NewJwt(cfg)
	_ = jwtService // sementara
}
