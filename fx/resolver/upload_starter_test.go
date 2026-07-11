package transferresolver

import (
	"testing"

	goframeworkupload "github.com/kordar/goframework-upload"
	"github.com/kordar/goupload_local"
)

func TestUploadStarterStorageResolver(t *testing.T) {
	const instanceID = "transfer-test"
	client := goupload_local.NewLocalUploader(t.TempDir(), "files", nil)
	if err := goframeworkupload.AddUploaderInstance(instanceID, client); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		goframeworkupload.RemoveUploaderInstance(instanceID)
	})

	r := NewUploadStarterStorageResolver()
	got, err := r.Resolve(t.Context(), instanceID)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Fatal("expected uploader")
	}

	if _, err := r.Resolve(t.Context(), "missing"); err == nil {
		t.Fatal("expected error for missing instance")
	}
}
