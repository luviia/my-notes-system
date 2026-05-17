# 云存储功能说明

本项目已接入对象存储式资源管理，用于保存笔记中的图片、音频、视频、PDF 和常见附件。

## 存储结构

- MySQL：保存资源元数据，包括用户 ID、笔记 ID、文件名、对象 Key、内容类型、大小和访问令牌。
- 对象存储：保存真实文件内容。
- Markdown：只保存资源访问地址，例如 `![image.png](/api/assets/1/token)`。

## 默认本地模式

未配置 MinIO 时，系统默认使用本地目录模拟对象存储：

```powershell
$env:STORAGE_BACKEND="local"
$env:LOCAL_STORAGE_ROOT="uploads/assets"
go run .
```

上传文件会写入 `uploads/assets`，该目录已加入 `.gitignore`。

## MinIO 模式

启动 MinIO 后配置以下环境变量：

```powershell
$env:STORAGE_BACKEND="minio"
$env:MINIO_ENDPOINT="127.0.0.1:9000"
$env:MINIO_ACCESS_KEY="minioadmin"
$env:MINIO_SECRET_KEY="minioadmin"
$env:MINIO_BUCKET="my-notes-assets"
$env:MINIO_USE_SSL="false"
go run .
```

如果未设置 `STORAGE_BACKEND`，但设置了 `MINIO_ENDPOINT`，系统会自动使用 MinIO。

## 上传接口

```http
POST /api/assets
Authorization: Bearer <token>
Content-Type: multipart/form-data

file=<文件>
note_id=<可选笔记ID>
```

返回结果中包含可直接插入 Markdown 的 `asset.markdown`。

## 访问接口

```http
GET /api/assets/:id/:token
```

图片预览不需要额外请求头，因为访问地址包含随机访问令牌，适合 Markdown `<img>` 直接加载。
