package history

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/art-83/elden-guide-desktop/src/models"
	_ "modernc.org/sqlite"
)

type Store struct{ db *sql.DB }

func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err = file.Close(); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`PRAGMA busy_timeout=3000;
 PRAGMA secure_delete=ON;
 CREATE TABLE IF NOT EXISTS conversations(id TEXT PRIMARY KEY,title TEXT NOT NULL,active INTEGER NOT NULL);
 CREATE TABLE IF NOT EXISTS messages(seq INTEGER PRIMARY KEY,conversation TEXT NOT NULL,call_id TEXT NOT NULL,started TEXT NOT NULL,provider TEXT NOT NULL,role TEXT NOT NULL CHECK(role IN ('user','assistant')),text TEXT NOT NULL);
 CREATE INDEX IF NOT EXISTS by_conversation ON messages(conversation,seq);`)
	if err != nil {
		db.Close()
		return nil, err
	}
	if err = addTimes(db); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db}, nil
}

// Files from earlier versions only have the start time of each call.
func addTimes(db *sql.DB) error {
	var found bool
	if err := db.QueryRow(`SELECT count(*)>0 FROM pragma_table_info('messages') WHERE name='at'`).Scan(&found); err != nil || found {
		return err
	}
	_, err := db.Exec(`ALTER TABLE messages ADD COLUMN at TEXT NOT NULL DEFAULT ''`)
	return err
}

func (s *Store) Close() error { return s.db.Close() }

// Save stores a finished call as its own conversation.
func (s *Store) Save(id, provider, started string, lines []models.VoiceMessage) error {
	var kept []models.VoiceMessage
	title := ""
	for _, m := range lines {
		m.Text = strings.TrimSpace(m.Text)
		if m.Text == "" || m.Role != "user" && m.Role != "assistant" {
			continue
		}
		if m.Role == "user" && title == "" {
			title = strings.Join(strings.Fields(m.Text), " ")
		}
		kept = append(kept, m)
	}
	if len(kept) == 0 {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Older files require the active column. Calls no longer share a selected thread.
	if _, err = tx.Exec(`INSERT INTO conversations(id,title,active) VALUES(?,substr(?,1,72),0)`, id, title); err != nil {
		return err
	}
	call := rand.Text()
	for _, m := range kept {
		if _, err = tx.Exec(`INSERT INTO messages(conversation,call_id,started,provider,role,text,at) VALUES(?,?,?,?,?,?,?)`, id, call, started, provider, m.Role, m.Text, m.At); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) List() ([]models.Conversation, error) {
	rows, err := s.db.Query(`SELECT c.id,c.title,max(m.started),count(*) FROM conversations c JOIN messages m ON m.conversation=c.id GROUP BY c.id ORDER BY max(m.seq) DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Conversation{}
	for rows.Next() {
		var v models.Conversation
		if err = rows.Scan(&v.ID, &v.Title, &v.Updated, &v.Count); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *Store) Read(id string) ([]models.TranscriptLine, error) {
	rows, err := s.db.Query(`SELECT role,text,at,provider,call_id,started FROM messages WHERE conversation=? ORDER BY seq`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.TranscriptLine{}
	for rows.Next() {
		var v models.TranscriptLine
		if err = rows.Scan(&v.Role, &v.Text, &v.At, &v.Provider, &v.CallID, &v.Started); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func changed(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return errors.New("conversation not found")
	}
	return nil
}

func (s *Store) Rename(id, title string) error {
	return changed(s.db.Exec("UPDATE conversations SET title=? WHERE id=?", title, id))
}

func (s *Store) Delete(id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = changed(tx.Exec("DELETE FROM conversations WHERE id=?", id)); err != nil {
		return err
	}
	if _, err = tx.Exec("DELETE FROM messages WHERE conversation=?", id); err != nil {
		return err
	}
	return tx.Commit()
}
