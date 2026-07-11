package transfer_starter

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	ginsysutil "github.com/kordar/ginsys/util"
	response "github.com/kordar/goframework_resp"
	rangeutil "github.com/kordar/gotransfer/range"
	"github.com/kordar/gotransfer/service"
)

// TransferController 通用文件传输控制器
type TransferController struct {
	transfer service.ChunkTransferService
}

func NewTransferController(transfer service.ChunkTransferService) *TransferController {
	return &TransferController{transfer: transfer}
}

// Upload 整文件上传（multipart）
func (c *TransferController) Upload(ctx *gin.Context) {
	f := TransferUploadForm{}
	if err := ginsysutil.DefaultGetValidParams(ctx, &f); err != nil {
		response.Error(ctx, err, nil)
		return
	}

	file, err := ctx.FormFile("file")
	if err != nil {
		response.Error(ctx, err, nil)
		return
	}

	targetFileName := strings.TrimRight(f.Target, "/") + "/" + file.Filename
	if f.Target == "" {
		targetFileName = file.Filename
	}

	fd, err := file.Open()
	if err != nil {
		response.Error(ctx, err, nil)
		return
	}
	defer fd.Close()

	if err := c.transfer.Upload(ctx.Request.Context(), f.Storage, targetFileName, fd); err != nil {
		response.Error(ctx, err, nil)
		return
	}
	response.Success(ctx, "上传成功", nil)
}

// Download 下载文件，支持 HTTP Range
func (c *TransferController) Download(ctx *gin.Context) {
	f := TransferDownloadForm{}
	if err := ginsysutil.DefaultGetValidParams(ctx, &f); err != nil {
		response.Error(ctx, err, nil)
		return
	}

	reqCtx := ctx.Request.Context()
	totalSize, err := c.transfer.Stat(reqCtx, f.Storage, f.FileName)
	if err != nil {
		response.Error(ctx, err, nil)
		return
	}

	rangeHeader := ctx.GetHeader("Range")
	start, end, err := rangeutil.ParseRange(rangeHeader, totalSize)
	if err != nil {
		ctx.AbortWithStatus(http.StatusRequestedRangeNotSatisfiable)
		return
	}

	rc, _, err := c.transfer.DownloadStream(reqCtx, f.Storage, f.FileName, start, end)
	if err != nil {
		response.Error(ctx, err, nil)
		return
	}
	defer rc.Close()

	contentLength := end - start + 1
	status := rangeutil.RangeRequestStatus(rangeHeader != "")

	ctx.Writer.Header().Set("Accept-Ranges", "bytes")
	ctx.Writer.Header().Set("Content-Disposition", "attachment; filename="+f.Name)
	if rangeHeader != "" {
		ctx.Writer.Header().Set("Content-Range", rangeutil.FormatContentRange(start, end, totalSize))
	}
	ctx.DataFromReader(status, contentLength, "application/octet-stream", rc, nil)
}

// UploadInit 创建分片上传会话
func (c *TransferController) UploadInit(ctx *gin.Context) {
	f := TransferUploadInitForm{}
	if err := ginsysutil.DefaultGetValidParams(ctx, &f); err != nil {
		response.Error(ctx, err, nil)
		return
	}

	info, err := c.transfer.InitUpload(ctx.Request.Context(), f.Storage, f.TargetPath, f.TotalSize, f.ChunkSize)
	if err != nil {
		response.Error(ctx, err, nil)
		return
	}
	response.Success(ctx, "", info)
}

// UploadChunk 上传单个分片
func (c *TransferController) UploadChunk(ctx *gin.Context) {
	uploadID := ctx.PostForm("uploadId")
	if uploadID == "" {
		uploadID = ctx.Query("uploadId")
	}
	partIndexStr := ctx.PostForm("partIndex")
	if partIndexStr == "" {
		partIndexStr = ctx.Query("partIndex")
	}
	partIndex, err := strconv.Atoi(partIndexStr)
	if err != nil {
		response.Error(ctx, fmt.Errorf("invalid partIndex"), nil)
		return
	}

	var reader io.Reader
	if file, err := ctx.FormFile("file"); err == nil {
		fd, err := file.Open()
		if err != nil {
			response.Error(ctx, err, nil)
			return
		}
		defer fd.Close()
		reader = fd
	} else {
		reader = ctx.Request.Body
	}

	if err := c.transfer.UploadChunk(ctx.Request.Context(), uploadID, partIndex, reader); err != nil {
		response.Error(ctx, err, nil)
		return
	}
	response.Success(ctx, "分片上传成功", nil)
}

// UploadComplete 完成分片上传
func (c *TransferController) UploadComplete(ctx *gin.Context) {
	f := TransferUploadCompleteForm{}
	if err := ginsysutil.DefaultGetValidParams(ctx, &f); err != nil {
		response.Error(ctx, err, nil)
		return
	}
	if err := c.transfer.CompleteUpload(ctx.Request.Context(), f.UploadID); err != nil {
		response.Error(ctx, err, nil)
		return
	}
	response.Success(ctx, "上传完成", nil)
}

// UploadStatus 查询分片上传进度
func (c *TransferController) UploadStatus(ctx *gin.Context) {
	f := TransferUploadStatusForm{}
	if err := ginsysutil.DefaultGetValidParams(ctx, &f); err != nil {
		response.Error(ctx, err, nil)
		return
	}
	info, err := c.transfer.GetUploadStatus(ctx.Request.Context(), f.UploadID)
	if err != nil {
		response.Error(ctx, err, nil)
		return
	}
	response.Success(ctx, "", info)
}
