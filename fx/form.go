package transfer_starter

import (
	"encoding/json"
	"strconv"
)

// FlexStorage 兼容字符串与数字的 storage 字段
type FlexStorage string

func (f *FlexStorage) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err == nil {
		*f = FlexStorage(s)
		return nil
	}
	var n int64
	if err := json.Unmarshal(b, &n); err == nil {
		*f = FlexStorage(strconv.FormatInt(n, 10))
		return nil
	}
	return nil
}

func (f FlexStorage) String() string { return string(f) }

// TransferUploadForm 整文件上传
type TransferUploadForm struct {
	Storage string `json:"storage" form:"storage" binding:"required"`
	Target  string `json:"target" form:"target"`
}

// TransferDownloadForm 文件下载
type TransferDownloadForm struct {
	Storage  string `json:"storage" form:"storage" binding:"required"`
	FileName string `json:"filename" form:"filename" binding:"required"`
	Name     string `json:"name" form:"name" binding:"required"`
}

// TransferUploadInitForm 分片上传初始化
type TransferUploadInitForm struct {
	Storage    string `json:"storage" form:"storage" binding:"required"`
	TargetPath string `json:"targetPath" form:"targetPath" binding:"required"`
	TotalSize  int64  `json:"totalSize" form:"totalSize" binding:"required"`
	ChunkSize  int    `json:"chunkSize" form:"chunkSize"`
}

// TransferUploadCompleteForm 完成分片上传
type TransferUploadCompleteForm struct {
	UploadID string `json:"uploadId" form:"uploadId" binding:"required"`
}

// TransferUploadStatusForm 查询上传进度
type TransferUploadStatusForm struct {
	UploadID string `json:"uploadId" form:"uploadId" binding:"required"`
}
