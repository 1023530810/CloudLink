package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var distFS embed.FS

// DistFS 返回前端构建产物的文件系统，已剥离 dist/ 前缀。
// 如果 dist 目录不存在（未构建前端），返回空文件系统。
func DistFS() (fs.FS, error) {
	return fs.Sub(distFS, "dist")
}
