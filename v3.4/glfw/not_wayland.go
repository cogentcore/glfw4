//go:build openbsd || ((linux || freebsd || netbsd) && x11 && !wayland)

package glfw

const WAYLAND = false
