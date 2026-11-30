//go:build linux && linuxbeta

package app

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"framelab/internal/analysis"
	"framelab/internal/hrec"
)

// LinuxBeta: the cut-down Linux build (-tags linuxbeta). The game runs under Proton or Wine;
// HitchRecorder records inside it, everything Windows-only is left out (see platform/linux_beta.go).
const LinuxBeta = true

func osName() string { return "linux" }

// feltFromHitch writes the stutter-key presses HitchRecorder noted (its MarkKey markers) to felt.txt
// as Unix ms, the same file the Windows editions write themselves.
func feltFromHitch(session string) int {
	f, err := hrec.Read(filepath.Join(session, analysis.FileHitch))
	if err != nil {
		return 0
	}
	u0 := f.Header.UnixMs0()
	var b strings.Builder
	n := 0
	for i := range f.Recs {
		r := &f.Recs[i]
		if r.Kind == hrec.KMark && r.Extra == hrec.MarkKey {
			fmt.Fprintf(&b, "%.0f\n", u0+float64(r.TUs)/1000)
			n++
		}
	}
	if n > 0 {
		os.WriteFile(filepath.Join(session, analysis.FileFelt), []byte(b.String()), 0o644)
	}
	return n
}

// osPath: a folder path as a folder picker, a file manager, a terminal or Wine gives it, made into a
// plain Linux path: file:// links, ~, Wine drive paths (Z:\home\me\... and the drive letters of the
// usual Wine prefixes) and backslashes.
func osPath(p string) string {
	if strings.HasPrefix(p, "file://") {
		if u, err := url.Parse(p); err == nil && u.Path != "" {
			p = u.Path
		}
	}
	if home, err := os.UserHomeDir(); err == nil && (p == "~" || strings.HasPrefix(p, "~/")) {
		p = filepath.Join(home, p[1:])
	}
	if len(p) >= 2 && p[1] == ':' && (p[0]|0x20) >= 'a' && (p[0]|0x20) <= 'z' {
		rest := strings.TrimLeft(strings.ReplaceAll(p[2:], `\`, "/"), "/")
		drive := strings.ToLower(p[:2])
		if drive == "z:" {
			return "/" + rest
		}
		home, _ := os.UserHomeDir()
		for _, pre := range []string{os.Getenv("WINEPREFIX"), filepath.Join(home, ".wine")} {
			if pre == "" {
				continue
			}
			if t, err := filepath.EvalSymlinks(filepath.Join(pre, "dosdevices", drive)); err == nil {
				return filepath.Join(t, rest)
			}
		}
		return p
	}
	if !strings.Contains(p, "/") && strings.Contains(p, `\`) {
		p = strings.ReplaceAll(p, `\`, "/")
	}
	return p
}

// exeRel: where the game's exe sits in its folder, written the way this OS writes paths
func exeRel() string { return "bin/x64/Cyberpunk2077.exe" }
