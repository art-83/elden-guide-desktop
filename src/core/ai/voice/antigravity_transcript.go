package voice

import (
	"bufio"
	"encoding/json"
	"io"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var conversationID = regexp.MustCompile(`\bconversation_id:([0-9a-f]{8}-(?:[0-9a-f]{4}-){3}[0-9a-f]{12})\b`)

// Match both the per-call workspace and the Live event in the same CLI log.
// Never pick a transcript by modification time alone.
func voiceFile(root, workspace string, started time.Time) string {
	logs, _ := filepath.Glob(filepath.Join(root, "log", "cli-*.log"))
	for i := len(logs) - 1; i >= 0 && i >= len(logs)-32; i-- {
		info, err := os.Lstat(logs[i])
		if err != nil || !info.Mode().IsRegular() || info.ModTime().Before(started) {
			continue
		}
		f, err := os.Open(logs[i])
		if err != nil {
			continue
		}
		scan := bufio.NewScanner(io.LimitReader(f, 8<<20))
		scan.Buffer(make([]byte, 4096), 1<<20)
		matched := false
		var id string
		for scan.Scan() {
			line := scan.Text()
			if strings.Contains(line, "Creating CLI server backend:") {
				matched = strings.Contains(filepath.ToSlash(line), "workspaceDirs=["+filepath.ToSlash(workspace)+"]")
				if !matched {
					break
				}
			}
			if matched && strings.Contains(line, "event voice_session_start ") {
				if m := conversationID.FindStringSubmatch(line); m != nil {
					id = m[1]
					break
				}
			}
		}
		f.Close()
		if id != "" {
			return filepath.Join(root, "voice_chats", id+".json")
		}
	}
	return ""
}

func (c *gravityCall) collect(workspace string, started time.Time) {
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	path := voiceFile(filepath.Join(home, ".gemini", "antigravity-cli"), workspace, started)
	if path == "" {
		log.Print("Melina could not identify the Antigravity voice session")
		return
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 16<<20 {
		log.Print("Melina transcript unavailable")
		return
	}
	var data struct {
		Chats []struct {
			StartedAt time.Time
			Lines     []struct {
				Role, Text string
				Time       time.Time
			}
		}
	}
	body, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(body, &data) != nil {
		log.Print("Invalid Antigravity transcript")
		return
	}
	for _, chat := range data.Chats {
		if chat.StartedAt.Before(started) || chat.StartedAt.After(time.Now()) {
			continue
		}
		for _, line := range chat.Lines {
			switch line.Role {
			case "ROLE_USER":
				c.messageAt("user", line.Text, line.Time)
			case "ROLE_VOICE":
				c.messageAt("assistant", line.Text, line.Time)
			}
		}
	}
}
