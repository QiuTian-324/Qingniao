package main

import (
	"context"
	"runtime"
)

// App 暴露给前端的 Go 能力。业务接口走 HTTP，这里只放窗口级、系统级的辅助方法。
type App struct {
	ctx context.Context
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) shutdown(ctx context.Context) {}

// Version 客户端版本号，前端可在「关于」里展示。
func (a *App) Version() string {
	return "0.1.0"
}

// Platform 运行平台，便于前端做差异化处理。
func (a *App) Platform() string {
	return runtime.GOOS
}

// OpenDevTools 调试用：打开 WebView 开发者工具。
func (a *App) OpenDevTools() {
	// wails 在 debug 构建下支持快捷键 F12，生产环境不开放
}
