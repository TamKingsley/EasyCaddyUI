package main

import "embed"

// webFS 将 web/ 下的前端产物编译进单个 Go 二进制，运行时零外部文件依赖。
//
//go:embed all:web
var webFS embed.FS
