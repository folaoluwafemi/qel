// Package backup dumps Qel's Postgres databases into object storage on a schedule.
// Notes, chats, briefs and memories live only in Postgres, so a lost volume without
// this would lose everything except uploaded files.
package backup

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/folabuilds/qel/server/internal/platform/storage"
)

type Runner struct {
	store       storage.ObjectStore
	databaseURL string
	databases   []string
	secret      string
	interval    time.Duration
	logger      *slog.Logger
}

// NewRunner backs up the DATABASE_URL database plus any extra databases on the same server.
func NewRunner(store storage.ObjectStore, databaseURL string, extra []string, secret string, interval time.Duration, logger *slog.Logger) *Runner {
	dbs := []string{""}
	dbs = append(dbs, extra...)
	return &Runner{store: store, databaseURL: databaseURL, databases: dbs, secret: secret, interval: interval, logger: logger}
}

func (r *Runner) Run(ctx context.Context) {
	if !r.store.Enabled() {
		r.logger.Warn("backup_disabled", "reason", "object storage not configured")
		return
	}
	if _, err := exec.LookPath("pg_dump"); err != nil {
		r.logger.Warn("backup_disabled", "reason", "pg_dump not installed")
		return
	}
	timer := time.NewTimer(2 * time.Minute)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			r.RunOnce(ctx, time.Now().UTC())
			timer.Reset(r.interval)
		}
	}
}

func (r *Runner) RunOnce(ctx context.Context, now time.Time) {
	for _, db := range r.databases {
		if err := r.dump(ctx, db, now); err != nil {
			r.logger.Error("backup_failed", "database", db, "err", err)
		}
	}
}

func (r *Runner) dump(ctx context.Context, database string, now time.Time) error {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Minute)
	defer cancel()

	target, name, password, err := databaseTarget(r.databaseURL, database)
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "qel-backup-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, name+".dump")

	// Password goes through the environment so it never shows up in the process list.
	cmd := exec.CommandContext(ctx, "pg_dump", "--format=custom", "--no-owner", "--file="+path, "--dbname="+target)
	cmd.Env = append(os.Environ(), "PGPASSWORD="+password)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("pg_dump %s: %w: %s", name, err, strings.TrimSpace(string(out)))
	}

	// Seven rolling daily slots plus one per month; each run overwrites its slot.
	for _, slot := range []string{"daily/" + strings.ToLower(now.Weekday().String()), "monthly/" + now.Format("2006-01")} {
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		key := r.key(slot, name)
		err = r.store.Put(ctx, key, "application/octet-stream", f)
		f.Close()
		if err != nil {
			return err
		}
		r.logger.Info("backup_uploaded", "database", name, "key", key)
	}
	return nil
}

// key adds a keyed digest so names stay stable for rotation but cannot be guessed.
func (r *Runner) key(slot, name string) string {
	mac := hmac.New(sha256.New, []byte(r.secret))
	mac.Write([]byte(slot + "/" + name))
	return fmt.Sprintf("backups/%s/%s-%s.dump", slot, name, hex.EncodeToString(mac.Sum(nil))[:32])
}

func databaseTarget(databaseURL, database string) (target, name, password string, err error) {
	u, err := url.Parse(databaseURL)
	if err != nil {
		return "", "", "", fmt.Errorf("parse database url")
	}
	if database != "" {
		u.Path = "/" + database
	}
	if u.User != nil {
		password, _ = u.User.Password()
		u.User = url.User(u.User.Username())
	}
	return u.String(), strings.TrimPrefix(u.Path, "/"), password, nil
}
