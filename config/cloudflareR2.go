package config

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsConfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/rs/zerolog/log"
)

func (cfg Config) LoadAwsConfig() aws.Config {
	conf, err := awsConfig.LoadDefaultConfig(
		context.TODO(),
		awsConfig.WithRegion("auto"),
		awsConfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(cfg.R2.ApiKey, cfg.R2.ApiSecret, ""),
		),
	)
	if err != nil {
		log.Fatal().Err(err).Msgf("unable to load AWS Config, %v", err)
	}

	log.Info().Msg("Success Loaded AWS Config")

	return conf
}
