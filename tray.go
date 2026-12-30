package main

// trayHooks 是系统托盘与主程序之间的回调集合。
type trayHooks struct {
	OpenConsole func()
	StartCaddy  func()
	StopCaddy   func()
	Quit        func()
	Status      func() bool // 当前 Caddy 是否在运行（从缓存读取，避免阻塞托盘线程）
}
