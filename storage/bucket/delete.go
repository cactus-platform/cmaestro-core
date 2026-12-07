package bucket

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// DeletePrefix removes every object below prefix and returns how many were
// removed. The prefix is a directory: "a/b" never matches "a/bc".
func (c *Client) DeletePrefix(ctx context.Context, prefix string) (int, error) {
	dir, err := normalizePrefix(prefix)
	if err != nil {
		return 0, err
	}
	if strings.TrimSpace(dir) == "" {
		return 0, errors.New("refusing to delete the whole bucket: a prefix is required")
	}
	removed := 0
	pages := s3.NewListObjectsV2Paginator(c.s3, &s3.ListObjectsV2Input{
		Bucket: aws.String(c.bucket),
		Prefix: aws.String(c.root + dir),
	})
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return removed, fmt.Errorf("list s3://%s/%s: %w", c.bucket, c.root+dir, err)
		}
		for _, object := range page.Contents {
			if _, err := c.s3.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String(c.bucket), Key: object.Key}); err != nil {
				return removed, fmt.Errorf("delete s3://%s/%s: %w", c.bucket, aws.ToString(object.Key), err)
			}
			removed++
		}
	}
	return removed, nil
}
