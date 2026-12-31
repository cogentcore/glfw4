//go:build (linux || freebsd || netbsd) && ((!x11 && !wayland) || wayland)

package glfw

/*
#include "glfw/src/wl_init.c"
#include "glfw/src/wl_monitor.c"
#include "glfw/src/wl_window.c"
*/
import "C"
