package platform

import (
	"os/exec"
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
