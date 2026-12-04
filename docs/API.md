# Transfer API

前后端统一的传输契约。`storage` 为存储标识：bucket 场景传数字 ID（如 `"1"`），upload-starter 场景传实例名（如默认 `"file"`，扩展 `"sys"`）。

## 整文件上传

`POST /transfer/upload`（multipart）

| 字段 | 类型 | 说明 |
|------|------|------|
| storage | string | 存储标识 |
| target | string | 目标目录（可选） |
| file | file | 文件 |

## 分片上传

### 初始化

`POST /transfer/upload/init`（JSON）

```json
{
  "storage": "1",
  "targetPath": "dir/file.zip",
  "totalSize": 10485760,
  "chunkSize": 5242880
}
```

响应：

```json
{
  "uploadId": "uuid",
  "chunkSize": 5242880,
  "totalSize": 10485760,
  "totalParts": 2,
  "uploadedParts": [],
  "strategy": "temp",
  "status": 0,
  "expiresAt": "2026-07-11T12:00:00Z"
}
```

### 上传分片

`POST|PUT /transfer/upload/chunk`（multipart）

| 字段 | 说明 |
|------|------|
| uploadId | 会话 ID |
| partIndex | 分片序号（从 0 开始） |
| file | 分片二进制 |

### 完成

`POST /transfer/upload/complete`

```json
{ "uploadId": "uuid" }
```

### 状态

`GET|POST /transfer/upload/status`

```json
{ "uploadId": "uuid" }
```

## 下载

`GET|POST /transfer/download`

| 字段 | 说明 |
|------|------|
| storage | 存储标识 |
| filename | 对象路径 |
| name | 下载文件名 |

支持 `Range: bytes=start-end`，响应 `206 Partial Content`。

## 常量

| 项 | 值 |
|----|-----|
| 分片阈值 | 5MB |
| Native multipart 阈值 | 100MB |
| 会话 TTL | 24h |

## 兼容路由

bucket-detail 仍可使用 `/bucket/upload/*`、`/bucket/detail/*`，行为不变。
