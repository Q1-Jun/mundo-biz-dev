# Mundo

校园资源平台mundo的前瞻版本。

## 交叉编译

如果想windows编译上传到服务器。

```
$env:CGO_ENABLED = "0"
$env:GOOS = "linux"
$env:GOARCH = "amd64"
go build -o main main.go
```
