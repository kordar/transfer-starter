package transfer_starter

import "github.com/gin-gonic/gin"

const DefaultRoutePrefix = "/transfer"

// RegisterRoutes 在已有路由组上注册传输 API（通常挂在鉴权中间件之后）
func RegisterRoutes(group gin.IRoutes, ctrl *TransferController, prefix string) {
	if ctrl == nil {
		return
	}
	if prefix == "" {
		prefix = DefaultRoutePrefix
	}

	group.POST(prefix+"/upload", ctrl.Upload)
	group.POST(prefix+"/upload/init", ctrl.UploadInit)
	group.PUT(prefix+"/upload/chunk", ctrl.UploadChunk)
	group.POST(prefix+"/upload/chunk", ctrl.UploadChunk)
	group.POST(prefix+"/upload/complete", ctrl.UploadComplete)
	group.GET(prefix+"/upload/status", ctrl.UploadStatus)
	group.POST(prefix+"/upload/status", ctrl.UploadStatus)
	group.POST(prefix+"/download", ctrl.Download)
	group.GET(prefix+"/download", ctrl.Download)
}
