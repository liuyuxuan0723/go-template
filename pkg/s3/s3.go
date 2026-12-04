package s3

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type Options struct {
	Bucket   string
	Region   string
	Endpoint string
}

type Client struct {
	client *s3.Client
	bucket string
}

func New(ctx context.Context, options Options) (*Client, error) {
	if strings.TrimSpace(options.Bucket) == "" {
		return nil, fmt.Errorf("S3 bucket is required")
	}
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(options.Region))
	if err != nil {
		return nil, fmt.Errorf("load S3 configuration: %w", err)
	}
	client := s3.NewFromConfig(cfg, func(s3Options *s3.Options) {
		if options.Endpoint != "" {
			s3Options.BaseEndpoint = aws.String(options.Endpoint)
		}
	})
	return &Client{client: client, bucket: options.Bucket}, nil
}

func (c *Client) Put(ctx context.Context, key string, body io.ReadSeeker, contentType string) error {
	input := &s3.PutObjectInput{Bucket: &c.bucket, Key: &key, Body: body}
	if contentType != "" {
		input.ContentType = &contentType
	}
	if _, err := c.client.PutObject(ctx, input); err != nil {
		return fmt.Errorf("put S3 object: %w", err)
	}
	return nil
}

func (c *Client) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	output, err := c.client.GetObject(ctx, &s3.GetObjectInput{Bucket: &c.bucket, Key: &key})
	if err != nil {
		return nil, fmt.Errorf("get S3 object: %w", err)
	}
	return output.Body, nil
}

func (c *Client) Delete(ctx context.Context, key string) error {
	if _, err := c.client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: &c.bucket, Key: &key}); err != nil {
		return fmt.Errorf("delete S3 object: %w", err)
	}
	return nil
}
