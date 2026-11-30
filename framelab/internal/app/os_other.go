//go:build !(linux && linuxbeta)

package app

// LinuxBeta is false in the Windows editions and the Linux dev server (see os_linuxbeta.go).
const LinuxBeta = false

func osName() string { return "" }

func feltFromHitch(session string) int { return 0 }

// osPath: a typed or picked folder path as this OS opens it (the Linux beta also takes Wine paths).
func osPath(p string) string { return p }

// exeRel: where the game's exe sits in its folder, written the way this OS writes paths
func exeRel() string { return `bin\x64\Cyberpunk2077.exe` }
