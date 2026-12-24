package voice

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
)

// The workstation audio protocol has no authentication. Accept only the PTY child.
func ownsAudioSocket(conn net.Conn, pid int) bool {
	table, err := os.ReadFile("/proc/net/tcp")
	if err != nil {
		return false
	}
	local := fmt.Sprintf("0100007F:%04X", conn.RemoteAddr().(*net.TCPAddr).Port)
	peer := fmt.Sprintf("0100007F:%04X", conn.LocalAddr().(*net.TCPAddr).Port)
	for row := range strings.SplitSeq(string(table), "\n") {
		fields := strings.Fields(row)
		if len(fields) < 10 || fields[1] != local || fields[2] != peer || fields[3] != "01" {
			continue
		}
		dir := "/proc/" + strconv.Itoa(pid) + "/fd/"
		files, _ := os.ReadDir(dir)
		for _, f := range files {
			target, _ := os.Readlink(dir + f.Name())
			if target == "socket:["+fields[9]+"]" {
				return true
			}
		}
	}
	return false
}
