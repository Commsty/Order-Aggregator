package s3

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	s3conn "menu-service/internal/connect/s3"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type s3Repository struct {
	storage *s3conn.S3Client
	log     *slog.Logger
}

func NewBinaryRepository(storage *s3conn.S3Client, log *slog.Logger) s3Repository {
	return s3Repository{
		storage: storage,
		log:     log,
	}
}

func (r s3Repository) DownloadURL(bucket, key string) string {
	return fmt.Sprintf("http://%s/%s/%s", r.storage.PublicAddress, bucket, key)
}

func (r s3Repository) UploadItemPhoto(ctx context.Context, key string, photo []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	var bucket string = "menuitems"

	_, err := r.storage.Client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      &bucket,
		Key:         &key,
		Body:        bytes.NewReader(photo),
		ContentType: aws.String("image/jpeg"),
	})
	if err != nil {
		return err
	}

	return nil
}
