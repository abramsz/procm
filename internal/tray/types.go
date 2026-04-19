package tray

// Callbacks daemon 传入的回调函数
type Callbacks struct {
	OnExit     func() // 点击退出时的回调
	OnShutdown func() // 点击 Shutdown Daemon 时的回调
	OnStart    func() // 点击 Start Daemon 时的回调
}
