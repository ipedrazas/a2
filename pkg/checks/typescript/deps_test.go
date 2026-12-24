package typescriptcheck

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/ipedrazas/a2/pkg/checker"
	"github.com/ipedrazas/a2/pkg/checkutil"
	"github.com/ipedrazas/a2/pkg/config"
	"github.com/stretchr/testify/suite"
)

type DepsTestSuite struct {
	suite.Suite
	tempDir string
	check   *DepsCheck
}

func (s *DepsTestSuite) SetupTest() {
	dir, err := os.MkdirTemp("", "ts-deps-test-*")
	s.NoError(err)
	s.tempDir = dir
	s.check = &DepsCheck{}
}

func (s *DepsTestSuite) TearDownTest() {
	if s.tempDir != "" {
		_ = os.RemoveAll(s.tempDir)
	}
}

func (s *DepsTestSuite) writeFile(name, content string) {
	path := filepath.Join(s.tempDir, name)
	dir := filepath.Dir(path)
	if dir != s.tempDir {
		err := os.MkdirAll(dir, 0755)
		s.NoError(err)
	}
	err := os.WriteFile(path, []byte(content), 0644)
	s.NoError(err)
}

func (s *DepsTestSuite) TestID() {
	s.Equal("typescript:deps", s.check.ID())
}

func (s *DepsTestSuite) TestName() {
	s.Equal("TypeScript Vulnerabilities", s.check.Name())
}

func (s *DepsTestSuite) TestRun_NoPackageJson() {
	result, err := s.check.Run(context.Background(), s.tempDir)

	s.NoError(err)
	s.False(result.Passed)
	s.Equal(checker.Fail, result.Status)
	s.Contains(result.Reason, "No package.json found")
}

func (s *DepsTestSuite) TestRun_ResultLanguage() {
	result, err := s.check.Run(context.Background(), s.tempDir)

	s.NoError(err)
	s.Equal(checker.LangTypeScript, result.Language)
}

func (s *DepsTestSuite) TestDetectPackageManager_Npm() {
	s.writeFile("package.json", `{}`)
	pm := packageManager(s.check.Config, s.tempDir)
	s.Equal("npm", pm)
}

func (s *DepsTestSuite) TestDetectPackageManager_Yarn() {
	s.writeFile("yarn.lock", "")
	pm := packageManager(s.check.Config, s.tempDir)
	s.Equal("yarn", pm)
}

func (s *DepsTestSuite) TestDetectPackageManager_Pnpm() {
	s.writeFile("pnpm-lock.yaml", "")
	pm := packageManager(s.check.Config, s.tempDir)
	s.Equal("pnpm", pm)
}

func (s *DepsTestSuite) TestHasSnyk_WithFile() {
	s.writeFile(".snyk", "{}")
	s.True(s.check.hasSnyk(s.tempDir))
}

func (s *DepsTestSuite) TestHasSnyk_WithCI() {
	s.writeFile(".github/workflows/ci.yml", `
jobs:
  security:
    steps:
      - uses: snyk/actions/node@master
`)
	s.True(s.check.hasSnyk(s.tempDir))
}

func (s *DepsTestSuite) TestHasSnyk_NoSnyk() {
	s.False(s.check.hasSnyk(s.tempDir))
}

// fakeTool puts an executable called name first on PATH that prints output to
// stderr and exits with code.
func (s *DepsTestSuite) fakeTool(name, output string, code int) {
	if runtime.GOOS == "windows" {
		s.T().Skip("uses a shell script as a fake tool")
	}
	dir := s.T().TempDir()
	script := fmt.Sprintf("#!/bin/sh\ncat >&2 <<'EOF'\n%s\nEOF\nexit %d\n", output, code)
	s.Require().NoError(os.WriteFile(filepath.Join(dir, name), []byte(script), 0755))
	s.T().Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func (s *DepsTestSuite) TestRun_WithDependabot() {
	s.writeFile("package.json", `{"name": "test"}`)
	s.writeFile(".github/dependabot.yml", "version: 2")
	s.fakeTool("npm", "found 0 vulnerabilities", 0)
	result, err := s.check.Run(context.Background(), s.tempDir)

	s.NoError(err)
	s.True(result.Passed)
	s.Contains(result.Reason, "Dependabot")
}

func (s *DepsTestSuite) TestRun_WithRenovate() {
	s.writeFile("package.json", `{"name": "test"}`)
	s.writeFile("renovate.json", `{}`)
	s.fakeTool("npm", "found 0 vulnerabilities", 0)
	result, err := s.check.Run(context.Background(), s.tempDir)

	s.NoError(err)
	s.True(result.Passed)
	s.Contains(result.Reason, "Renovate")
}

func (s *DepsTestSuite) TestRun_BunVulnerable() {
	s.writeFile("package.json", `{"name": "test"}`)
	s.writeFile("bun.lock", "{}")
	s.fakeTool("bun", "minimist@1.2.0\n  critical: Prototype Pollution\n\n1 vulnerability (1 critical)", 1)
	result, err := s.check.Run(context.Background(), s.tempDir)

	s.NoError(err)
	s.Equal(checker.Warn, result.Status)
	s.Contains(result.Reason, "High/critical vulnerabilities found. Run: bun audit")
}

// A configured scanner must not hide an audit that did not run.
func (s *DepsTestSuite) TestRun_BunMissingLockfile() {
	s.writeFile("package.json", `{"name": "test"}`)
	s.writeFile("renovate.json", `{}`)
	s.check.Config = &config.TypeScriptLanguageConfig{PackageManager: "bun"}
	s.fakeTool("bun", "error: missing lockfile, nothing to audit", 1)
	result, err := s.check.Run(context.Background(), s.tempDir)

	s.NoError(err)
	s.Equal(checker.Warn, result.Status)
	s.Contains(result.Reason, "Security audit failed (bun audit): error: missing lockfile")
	s.Contains(result.Reason, "Renovate")
}

func (s *DepsTestSuite) TestClassifyAudit() {
	tests := []struct {
		name, output string
		code         int
		want         auditOutcome
	}{
		{"clean", "found 0 vulnerabilities", 0, auditClean},
		{"npm single severity", "1 high severity vulnerability", 1, auditSevere},
		{"npm mixed", "3 vulnerabilities (1 moderate, 2 critical)", 1, auditSevere},
		{"pnpm moderate", "2 vulnerabilities found\nSeverity: 2 moderate", 1, auditMinor},
		{"yarn", "1 vulnerabilities found - Packages audited: 5\nSeverity: 1 High", 8, auditSevere},
		{"colored", "\x1b[31m1 vulnerability\x1b[0m (1 critical)", 1, auditSevere},
		{"npm ENOLOCK", "npm error code ENOLOCK\nnpm error audit This command requires an existing lockfile.", 1, auditFailed},
		{"mentions vulnerabilities", "error: could not fetch high severity vulnerabilities", 1, auditFailed},
	}
	for _, tt := range tests {
		res := &checkutil.CommandResult{Stdout: tt.output, ExitCode: tt.code}
		s.Equal(tt.want, classifyAudit(res), tt.name)
	}
}

func TestDepsTestSuite(t *testing.T) {
	suite.Run(t, new(DepsTestSuite))
}
