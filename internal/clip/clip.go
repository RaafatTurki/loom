package clip

import (
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"loom/internal/platform"
)

func Copy(text string) string {
	via := ""
	for _, c := range platform.Clipboard.Find() {
		cmd := exec.Command(c[0], c[1:]...)
		cmd.Stdin = strings.NewReader(text)
		if cmd.Run() == nil {
			via = c[0]
			break
		}
	}
	fmt.Fprintf(os.Stdout, "\x1b]52;c;%s\x07", base64.StdEncoding.EncodeToString([]byte(text)))
	if via == "" {
		return "terminal"
	}
	return via
}
