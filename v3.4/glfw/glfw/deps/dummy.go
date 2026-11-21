//go:build required
// +build required

// Package dummy prevents go tooling from stripping the c dependencies.
package dummy

import (
	// Prevent go tooling from stripping out the c source files.
	_ "github.com/cogentcore/glfw4/v3.4/glfw/glfw/deps/glad"
	_ "github.com/cogentcore/glfw4/v3.4/glfw/glfw/deps/mingw"
	_ "github.com/cogentcore/glfw4/v3.4/glfw/glfw/deps/wayland"
)
