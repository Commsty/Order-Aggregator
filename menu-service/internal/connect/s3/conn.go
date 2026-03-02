package sconn

import (
	"context"
	"fmt"
	"menu-service/config"
	"net"
	"strconv"

	"github.com/aws/aws-sdk-go-v2/aws"
	s3config "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type S3Client struct {
	*s3.Client
	PublicAddress string
}

func Init(ctx context.Context, cfg *config.AppConfiguration) (*S3Client, error) {

	privateConnURL := fmt.Sprintf("%s://%s", cfg.S3.Protocol,
		net.JoinHostPort(cfg.S3.PrivateHost, strconv.Itoa(cfg.S3.PrivatePort)),
	)

	credProvider := aws.CredentialsProviderFunc(func(ctx context.Context) (aws.Credentials, error) {
		return aws.Credentials{
			AccessKeyID:     cfg.S3.User,
			SecretAccessKey: cfg.S3.Password,
		}, nil
	})

	awsCfg, err := s3config.LoadDefaultConfig(ctx,
		s3config.WithCredentialsProvider(credProvider),
		s3config.WithRegion(cfg.S3.Region),
	)
	if err != nil {
		return nil, err
	}

	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.UsePathStyle = true
		o.BaseEndpoint = &privateConnURL
	})

	if err := ensureSchema(ctx, client); err != nil {
		return nil, err
	}

	return &S3Client{
		Client:        client,
		PublicAddress: net.JoinHostPort(cfg.S3.PublicHost, strconv.Itoa(cfg.S3.PublicPort)),
	}, nil
}
