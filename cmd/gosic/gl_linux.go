package main

import "os"

// preferDesktopGL steers Ebitengine to desktop OpenGL (GLX) instead of
// OpenGL ES. Ebitengine tries ES first; through GLVND on X11 that can resolve
// to Mesa's EGL even on NVIDIA machines, where Mesa cannot drive the GPU and
// falls back to software rendering (measured: 27 fps idle → 51 with GLX).
// SteamEnv=1 is the switch Ebitengine reads to skip ES (it only gates that
// choice). Set GOSIC_GL=es to keep OpenGL ES.
func preferDesktopGL() {
	if os.Getenv("GOSIC_GL") == "es" || os.Getenv("SteamEnv") != "" {
		return
	}
	_ = os.Setenv("SteamEnv", "1")
}
