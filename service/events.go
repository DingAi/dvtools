package service

import "github.com/wailsapp/wails/v3/pkg/application"

// emitEvent 向所有前端窗口广播一个 Wails 自定义事件。
// 使用 application.Get() 而不是在构造函数里持有 app，便于服务在 main.go 中先注册再创建 app。
func emitEvent(name string, data any) {
	app := application.Get()
	if app == nil || app.Event == nil {
		return
	}
	app.Event.Emit(name, data)
}
