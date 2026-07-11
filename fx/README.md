# transfer-starter/fx

Fx 模块，提供 `ChunkTransferService`、`TransferController` 与可选路由注册。

## goadmin 集成

goadmin 将 `/transfer/*` 挂到 admin 鉴权路由组（`auto_register_routes = false`），并注册：

- `UploadStarterStorageResolver` — upload-starter 实例
- `BucketStorageResolver` — sys_bucket 多桶

## 配置示例

```toml
[transfer]
enabled = true
route_prefix = "/transfer"
redis_key_prefix = "goadmin:transfer:upload_session:"
auto_register_routes = false
```
