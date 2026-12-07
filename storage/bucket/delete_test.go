package bucket

import (
	"context"
	"testing"
)

func TestDeletePrefixRefusesTheWholeBucket(t *testing.T) {
	client := &Client{bucket: "bucket", root: "root/"}
	for _, prefix := range []string{"", "/", "  ", "../x"} {
		if _, err := client.DeletePrefix(context.Background(), prefix); err == nil {
			t.Fatalf("DeletePrefix(%q) must fail", prefix)
		}
	}
}
