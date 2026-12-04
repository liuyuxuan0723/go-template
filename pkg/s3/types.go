package s3

import (
	"context"
	"io"
)

// Interface is a bucket-scoped object client. Callers must close bodies returned by Get.
type Interface interface {
	Put(ctx context.Context, key string, body io.ReadSeeker, contentType string) error
	Get(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
}
