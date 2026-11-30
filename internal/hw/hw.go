package hw

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"loom/internal/platform"
)

const GiB = 1 << 30

type Device struct {
	ID    string
	Name  string
	Total int64
	Free  int64
}

func (d Device) Short() string {
	n := parenRe.ReplaceAllString(d.Name, "")
	for _, p := range []string{"AMD ", "Radeon ", "NVIDIA ", "GeForce ", "Intel(R) ", "Arc(TM) "} {
		n = strings.TrimPrefix(n, p)
	}
	return strings.TrimSpace(n)
}

type Hardware struct {
	Server  string
	CLI     string
	Version string
	Devices []Device
	RAM     int64
}

func (h Hardware) Installed() bool { return h.Server != "" }

func (h Hardware) Primary() (Device, bool) {
	if len(h.Devices) == 0 {
		return Device{}, false
	}
	return h.Devices[0], true
}

func (h Hardware) VRAM(id string) int64 {
	for _, d := range h.Devices {
		if id == "" || d.ID == id {
			return d.Total
		}
	}
	return 0
}

var (
	parenRe   = regexp.MustCompile(`\s*\([^)]*\)`)
	deviceRe  = regexp.MustCompile(`^\s*(\S+): (.+) \((\d+) MiB, (\d+) MiB free\)\s*$`)
	versionRe = regexp.MustCompile(`build (\d+)`)
)

const InstallHelp = "Install llama.cpp (https://github.com/ggml-org/llama.cpp#quick-start), or set $LOOM_LLAMA to the folder that holds llama-server."

func Llama(name string) string {
	if dir := os.Getenv("LOOM_LLAMA"); dir != "" {
		return filepath.Join(dir, name)
	}
	return name
}

func Detect() Hardware {
	h := Hardware{RAM: platform.AvailableRAM()}
	h.CLI, _ = exec.LookPath(Llama("llama-cli"))
	server, err := exec.LookPath(Llama("llama-server"))
	if err != nil {
		return h
	}
	h.Server = server
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if out, err := exec.CommandContext(ctx, server, "--version").CombinedOutput(); err == nil || len(out) > 0 {
		if m := versionRe.FindStringSubmatch(string(out)); m != nil {
			h.Version = "b" + m[1]
		}
	}
	out, _ := exec.CommandContext(ctx, server, "--list-devices").CombinedOutput()
	sc := bufio.NewScanner(strings.NewReader(string(out)))
	for sc.Scan() {
		if m := deviceRe.FindStringSubmatch(sc.Text()); m != nil {
			total, _ := strconv.ParseInt(m[3], 10, 64)
			free, _ := strconv.ParseInt(m[4], 10, 64)
			h.Devices = append(h.Devices, Device{ID: m[1], Name: m[2], Total: total << 20, Free: free << 20})
		}
	}
	h.Devices = dedicated(h.Devices, platform.CPU())
	return h
}

func dedicated(devs []Device, cpu string) []Device {
	var out []Device
	for _, d := range devs {
		if cpu == "" || !strings.HasPrefix(d.Name, cpu) {
			out = append(out, d)
		}
	}
	if len(out) == 0 {
		return devs
	}
	return out
}
