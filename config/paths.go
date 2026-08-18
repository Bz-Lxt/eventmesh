package config

import (
	"path/filepath"
	"strings"
)

func SQLitePath(dir string) string {
	return filepath.Join(dir, "mesh.sqlite")
}

func WALPath(dir string) string {
	return filepath.Join(dir, "journal.wal")
}

func SegmentsDir(dir string) string {
	return filepath.Join(dir, "segments")
}

func SplitHostPort(addr string) (string, string) {
	addr = strings.TrimSpace(addr)
	i := strings.LastIndex(addr, ":")
	if i < 0 {
		return addr, ""
	}
	return addr[:i], addr[i+1:]
}

func EnvName(field string) string {
	return envPrefix() + "_" + strings.ToUpper(strings.ReplaceAll(field, "-", "_"))
}
