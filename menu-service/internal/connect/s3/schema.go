package sconn

import (
	"context"
	"errors"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
)

var buckets = []string{"menuitems", "toppings"}

const policy = `{
		"Version": "2012-10-17",
		"Statement": [
			{
				"Effect": "Allow",
				"Principal": "*",
				"Action": ["s3:GetObject"],
				"Resource": ["arn:aws:s3:::%s/*"]
			}
		]
	}`

func ensureSchema(ctx context.Context, client *s3.Client) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	for _, bucketName := range buckets {

		_, err := client.CreateBucket(ctx, &s3.CreateBucketInput{
			Bucket: aws.String(bucketName),
		})
		if err != nil {
			var awsErr smithy.APIError
			if errors.As(err, &awsErr) && awsErr.ErrorCode() == "BucketAlreadyOwnedByYou" {
				return nil
			} else {
				return err
			}
		}

		policy := fmt.Sprintf(policy, bucketName)

		_, err = client.PutBucketPolicy(ctx, &s3.PutBucketPolicyInput{
			Bucket: aws.String(bucketName),
			Policy: aws.String(policy),
		})
		if err != nil {
			return err
		}
	}

	return nil
}
