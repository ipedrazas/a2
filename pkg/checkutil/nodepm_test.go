package checkutil

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDetectNodePackageManager(t *testing.T) {
	tests := []struct {
		name     string
		files    []string
		override string
		want     string
	}{
		{"no lockfile", nil, "", "npm"},
		{"npm", []string{"package-lock.json"}, "", "npm"},
		{"bun text lockfile", []string{"bun.lock"}, "", "bun"},
		{"bun binary lockfile", []string{"bun.lockb"}, "auto", "bun"},
		{"bun before npm", []string{"bun.lock", "package-lock.json"}, "", "bun"},
		{"yarn before bun", []string{"bun.lock", "yarn.lock"}, "", "yarn"},
		{"pnpm before yarn", []string{"yarn.lock", "pnpm-lock.yaml"}, "", "pnpm"},
		{"override wins over bun.lock", []string{"bun.lock"}, "npm", "npm"},
		{"override without lockfile", nil, "bun", "bun"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for _, f := range tt.files {
				require.NoError(t, os.WriteFile(filepath.Join(dir, f), nil, 0644))
			}
			assert.Equal(t, tt.want, DetectNodePackageManager(dir, tt.override))
		})
	}
}

const bunOutdatedTable = `bun outdated v1.5.0 (9749a871a)
|------------------------------------------|
| Package      | Current | Update | Latest |
|--------------|---------|--------|--------|
| minimist     | 1.2.0   | 1.2.0  | 1.2.8  |
|--------------|---------|--------|--------|
| is-odd (dev) | 1.0.0   | 1.0.0  | 3.0.1  |
|------------------------------------------|
`

func TestCountNodeOutdated(t *testing.T) {
	const npmError = `{"error": {"code": "ECONNREFUSED", "summary": "request failed"}}`
	tests := []struct {
		name, pm, stdout, stderr string
		code                     int
		want                     int
		wantErr                  string
	}{
		{"bun outdated", "bun", bunOutdatedTable, "", 0, 2, ""},
		{"bun colored", "bun", "│ \x1b[1mPackage\x1b[0m │ Current │\n├───┼───┤\n│ minimist\x1b[2m\x1b[0m │ 1.2.0 │\n", "", 0, 1, ""},
		{"bun up to date", "bun", "bun outdated v1.5.0 (9749a871a)\n", "", 0, 0, ""},
		{"bun missing lockfile", "bun", "bun outdated v1.5.0\n", "error: missing lockfile, nothing outdated\nnote: x", 1, 0, "error: missing lockfile, nothing outdated note: x"},
		{"npm up to date", "npm", "{}", "", 0, 0, ""},
		{"npm empty", "npm", "", "", 0, 0, ""},
		{"npm outdated", "npm", `{"a": {"latest": "2.0.0"}, "b": [{"latest": "3.0.0"}]}`, "", 1, 2, ""},
		{"npm error", "npm", npmError, "", 1, 0, "ECONNREFUSED: request failed"},
		{"package called error", "npm", `{"error": {"current": "1.0.0", "latest": "2.0.0"}}`, "", 1, 1, ""},
		{"fails without output", "npm", "", "boom", 1, 0, "boom"},
		{"yarn error line", "yarn", `{"type":"error","data":"offline"}`, "offline", 1, 0, "offline"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := countNodeOutdated(&CommandResult{Stdout: tt.stdout, Stderr: tt.stderr, ExitCode: tt.code}, tt.pm)
			if tt.wantErr != "" {
				assert.EqualError(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
