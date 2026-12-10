module ryoku/oni/runtime

go 1.26

require (
	github.com/godbus/dbus/v5 v5.2.2
	golang.org/x/sys v0.44.0
	ryoku-wm v0.0.0
)

require github.com/BurntSushi/toml v1.6.0 // indirect

replace ryoku-wm => ../../lib/wm
