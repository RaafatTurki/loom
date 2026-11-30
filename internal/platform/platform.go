package platform

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/mem"
)

type Helper struct {
	Try     [][]string
	Install string
}

func (h Helper) Find() [][]string {
	var out [][]string
	for _, argv := range h.Try {
		if _, err := exec.LookPath(argv[0]); err == nil {
			out = append(out, argv)
		}
	}
	return out
}

var Clipboard, Browser = helpers()

func helpers() (clipboard, browser Helper) {
	switch runtime.GOOS {
	case "darwin":
		return Helper{Try: [][]string{{"pbcopy"}}}, Helper{Try: [][]string{{"open"}}}
	case "windows":
		return Helper{Try: [][]string{{"clip"}}}, Helper{Try: [][]string{{"rundll32", "url.dll,FileProtocolHandler"}}}
	}
	return Helper{
			Try:     [][]string{{"wl-copy"}, {"xclip", "-selection", "clipboard"}, {"xsel", "--clipboard", "--input"}},
			Install: "Install wl-clipboard or xclip.",
		},
		Helper{Try: [][]string{{"xdg-open"}}, Install: "Install xdg-utils."}
}

func DataDir() string {
	switch runtime.GOOS {
	case "windows":
		if d := os.Getenv("LocalAppData"); d != "" {
			return d
		}
	case "darwin":
		if d, err := os.UserConfigDir(); err == nil {
			return d
		}
	default:
		if d := os.Getenv("XDG_DATA_HOME"); d != "" {
			return d
		}
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share")
}

const EditFlags = runtime.GOOS == "linux"

func AvailableRAM() int64 {
	m, err := mem.VirtualMemory()
	if err != nil {
		return 0
	}
	return int64(m.Available)
}

func CPU() string {
	c, err := cpu.Info()
	if err != nil || len(c) == 0 {
		return ""
	}
	return strings.TrimSpace(c[0].ModelName)
}

func DiskFree(dir string) int64 {
	u, err := disk.Usage(dir)
	if err != nil {
		return 0
	}
	return int64(u.Free)
}
