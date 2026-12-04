# transfer-starter

通用文件传输 HTTP Starter，基于 [gotransfer](https://github.com/kordar/gotransfer)。

## 路由

默认前缀 `/transfer`：

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/transfer/upload` | 整文件上传 |
| POST | `/transfer/upload/init` | 分片初始化 |
| POST/PUT | `/transfer/upload/chunk` | 上传分片 |
| POST | `/transfer/upload/complete` | 完成合并 |
| GET/POST | `/transfer/upload/status` | 查询进度 |
| GET/POST | `/transfer/download` | 下载（支持 Range） |

请求体使用 `storage` 字段（bucketId 或 upload 实例名，如 `"1"` / `"file"`）。

## Fx 接入

```go
transferstarterfx.Module(transferstarterfx.ModuleConfig{
    RoutePrefix: "/transfer",
    AutoRegisterRoutes: true,
}),
fx.Provide(
    fx.Annotate(
        transferresolver.NewUploadStarterStorageResolver,
        fx.As(new(resolver.StorageResolver)),
        fx.ResultTags(`group:"transfer-storage-resolvers"`),
    ),
),
```

## 存储解析器

- `resolver/upload_starter.go` — `storage: "file"` 等 upload-starter 实例（`sys` 为扩展备用）
- 应用层可追加 `BucketStorageResolver` 等自定义解析器到 `group:"transfer-storage-resolvers"`
