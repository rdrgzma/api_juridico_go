package commands

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/db"
)

type BackupDB struct{}

func (*BackupDB) Name() string { return "juridico:backup-db" }
func (*BackupDB) Description() string {
	return "Cria backup consistente do banco SQLite em storage/backups mantendo os 7 mais recentes"
}

func (*BackupDB) Run(ctx context.Context, c *console.Console) error {
	c.Info("Gerando backup do banco SQLite...")

	destinoDir := filepath.Join("storage", "backups")
	if err := os.MkdirAll(destinoDir, 0o755); err != nil {
		return err
	}

	nome := fmt.Sprintf("database-%s.sqlite", time.Now().UTC().Format("2006-01-02-150405"))
	destino := filepath.ToSlash(filepath.Join(destinoDir, nome))

	// VACUUM INTO cria uma cópia consistente mesmo com o servidor em execução
	if _, err := db.Exec(ctx, fmt.Sprintf("VACUUM INTO '%s'", strings.ReplaceAll(destino, "'", "''"))); err != nil {
		return fmt.Errorf("vacuum into: %w", err)
	}

	// Mantém apenas os 7 backups mais recentes
	entries, err := os.ReadDir(destinoDir)
	if err == nil {
		var files []string
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".sqlite") {
				files = append(files, e.Name())
			}
		}
		sort.Strings(files)
		for len(files) > 7 {
			_ = os.Remove(filepath.Join(destinoDir, files[0]))
			files = files[1:]
		}
	}

	c.Line("Backup salvo em: " + destino)
	return nil
}
