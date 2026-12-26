package cloudflare

import (
	"context"
	"strings"

	"moonshot/config"
	"moonshot/internal/core/domain/entity"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/rs/zerolog/log"
)

type CloudflareR2Adapter interface {
	UploadImage(ctx context.Context, req entity.FileUploadEntity) (string, error)
}

type cloudflareR2Adapter struct {
	client  *s3.Client
	bucket  string
	baseURL string
}

func (a *cloudflareR2Adapter) UploadImage(ctx context.Context, req entity.FileUploadEntity) (string, error) {
	_, err := a.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(a.bucket),
		Key:         aws.String(req.Name),
		Body:        req.Body,
		ContentType: aws.String(req.ContentType),
	})
	if err != nil {
		log.Error().Err(err).Msg("[CloudflareR2-1] UploadImage")
		return "", err
	}

	return a.baseURL + "/" + req.Name, nil
}

func NewCloudflareR2Adapter(client *s3.Client, cfg *config.Config) CloudflareR2Adapter {
	return &cloudflareR2Adapter{
		client:  client,
		bucket:  cfg.R2.Name,
		baseURL: strings.TrimRight(cfg.R2.PublicUrl, "/"),
	}
}
