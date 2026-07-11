package transferresolver

import (
	"context"
	"fmt"

	goframeworkupload "github.com/kordar/goframework-upload"
	"github.com/kordar/gotransfer/resolver"
	"github.com/kordar/goupload"
)

// UploadStarterStorageResolver 将 upload-starter 实例名映射为 storageKey
type UploadStarterStorageResolver struct{}

var _ resolver.StorageResolver = (*UploadStarterStorageResolver)(nil)

func NewUploadStarterStorageResolver() *UploadStarterStorageResolver {
	return &UploadStarterStorageResolver{}
}

func (r *UploadStarterStorageResolver) Resolve(ctx context.Context, storageKey string) (goupload.BucketUploader, error) {
	if storageKey == "" {
		return nil, resolver.ErrStorageNotFound
	}
	if !goframeworkupload.HasUploaderInstance(storageKey) {
		return nil, resolver.ErrStorageNotFound
	}
	client := goframeworkupload.GetUploaderClient(storageKey)
	if client == nil {
		return nil, fmt.Errorf("upload instance %q not initialized", storageKey)
	}
	return client, nil
}
