package nodecheck

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/ipedrazas/a2/pkg/checker"
	"github.com/ipedrazas/a2/pkg/config"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

// DepsTestSuite is the test suite for the deps check.
type DepsTestSuite struct {
	suite.Suite
	tempDir string
}

// SetupTest is called before each test method.
func (suite *DepsTestSuite) SetupTest() {
	dir, err := os.MkdirTemp("", "a2-node-deps-test-*")
	suite.NoError(err)
	suite.tempDir = dir
}

// TearDownTest is called after each test method.
func (suite *DepsTestSuite) TearDownTest() {
	if suite.tempDir != "" {
		_ = os.RemoveAll(suite.tempDir)
	}
}

// createTempFile creates a temporary file with the given content.
func (suite *DepsTestSuite) createTempFile(name, content string) string {
	filePath := filepath.Join(suite.tempDir, name)
	err := os.WriteFile(filePath, []byte(content), 0644)
	suite.NoError(err)
	return filePath
}

// TestDepsCheck_Run_NoPackageJSON tests that DepsCheck returns Fail when package.json doesn't exist.
func (suite *DepsTestSuite) TestDepsCheck_Run_NoPackageJSON() {
	check := &DepsCheck{}

	result, err := check.Run(context.Background(), suite.tempDir)

	suite.NoError(err)
	suite.False(result.Passed)
	suite.Equal(checker.Fail, result.Status)
	suite.Contains(result.Reason, "package.json not found")
	suite.Equal("node:deps", result.ID)
	suite.Equal("Node Vulnerabilities", result.Name)
}

// fakeTool puts an executable called name first on PATH. It records its arguments
// in the returned file, prints stdout and stderr, and exits with code.
func fakeTool(t *testing.T, name, stdout, stderr string, code int) (argsFile string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("uses a shell script as a fake tool")
	}
	dir := t.TempDir()
	argsFile = filepath.Join(dir, "args")
	script := fmt.Sprintf("#!/bin/sh\necho \"$@\" >> '%s'\ncat <<'EOF'\n%s\nEOF\ncat >&2 <<'EOF'\n%s\nEOF\nexit %d\n",
		argsFile, stdout, stderr, code)
	if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return argsFile
}

const bunVulnerable = `{"minimist":[{"id":1097678,"title":"Prototype Pollution","severity":"critical"},{"id":1096465,"title":"Prototype Pollution","severity":"moderate"}]}`

const npmNoLock = `{"error": {"code": "ENOLOCK", "summary": "This command requires an existing lockfile.", "detail": ""}}`

// TestDepsCheck_Run_Audit tests the result for each audit outcome.
func (suite *DepsTestSuite) TestDepsCheck_Run_Audit() {
	tests := []struct {
		name, lockfile, tool, stdout, stderr string
		code                                 int
		status                               checker.Status
		reason                               string
	}{
		{"bun clean", "bun.lock", "bun", `{}`, "", 0, checker.Pass, "No known vulnerabilities found (bun audit)"},
		{"bun vulnerable", "bun.lock", "bun", bunVulnerable, "", 1, checker.Warn, "2 vulnerabilities found"},
		{"bun binary lockfile", "bun.lockb", "bun", bunVulnerable, "", 1, checker.Warn, "2 vulnerabilities found"},
		{"bun missing lockfile", "bun.lock", "bun", "", "error: missing lockfile, nothing to audit", 1, checker.Warn, "missing lockfile"},
		{"bun fails with empty report", "bun.lock", "bun", `{}`, "error: offline", 1, checker.Warn, "error: offline"},
		{"npm missing lockfile", "", "npm", npmNoLock, "npm error code ENOLOCK", 1, checker.Warn, "ENOLOCK: This command requires"},
		{"npm not JSON", "", "npm", "oops", "", 0, checker.Warn, "Security audit failed (npm audit)"},
	}
	for _, tt := range tests {
		suite.T().Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"test"}`), 0644))
			if tt.lockfile != "" {
				require.NoError(t, os.WriteFile(filepath.Join(dir, tt.lockfile), nil, 0644))
			}
			argsFile := fakeTool(t, tt.tool, tt.stdout, tt.stderr, tt.code)

			result, err := (&DepsCheck{}).Run(context.Background(), dir)

			require.NoError(t, err)
			require.Equal(t, tt.status, result.Status, result.Reason)
			require.Contains(t, result.Reason, tt.reason)
			args, err := os.ReadFile(argsFile)
			require.NoError(t, err)
			require.Equal(t, "audit --json\n", string(args))
		})
	}
}

// TestDepsCheck_Run_ToolMissing tests that a missing package manager never passes.
func (suite *DepsTestSuite) TestDepsCheck_Run_ToolMissing() {
	suite.createTempFile("package.json", `{"name": "test"}`)
	suite.createTempFile("bun.lock", "{}")
	suite.T().Setenv("PATH", suite.T().TempDir())

	result, err := (&DepsCheck{}).Run(context.Background(), suite.tempDir)

	suite.NoError(err)
	suite.Equal(checker.Warn, result.Status)
}

// TestDepsCheck_ID tests that DepsCheck returns correct ID.
func (suite *DepsTestSuite) TestDepsCheck_ID() {
	check := &DepsCheck{}
	suite.Equal("node:deps", check.ID())
}

// TestDepsCheck_Name tests that DepsCheck returns correct name.
func (suite *DepsTestSuite) TestDepsCheck_Name() {
	check := &DepsCheck{}
	suite.Equal("Node Vulnerabilities", check.Name())
}

// TestDepsCheck_DetectPackageManager_NPM tests npm detection (default).
func (suite *DepsTestSuite) TestDepsCheck_DetectPackageManager_NPM() {
	suite.createTempFile("package.json", `{"name": "test", "version": "1.0.0"}`)

	check := &DepsCheck{}
	pm := packageManager(check.Config, suite.tempDir)

	suite.Equal("npm", pm)
}

// TestDepsCheck_DetectPackageManager_Yarn tests yarn detection from yarn.lock.
func (suite *DepsTestSuite) TestDepsCheck_DetectPackageManager_Yarn() {
	suite.createTempFile("package.json", `{"name": "test", "version": "1.0.0"}`)
	suite.createTempFile("yarn.lock", "# yarn lockfile v1")

	check := &DepsCheck{}
	pm := packageManager(check.Config, suite.tempDir)

	suite.Equal("yarn", pm)
}

// TestDepsCheck_DetectPackageManager_PNPM tests pnpm detection from pnpm-lock.yaml.
func (suite *DepsTestSuite) TestDepsCheck_DetectPackageManager_PNPM() {
	suite.createTempFile("package.json", `{"name": "test", "version": "1.0.0"}`)
	suite.createTempFile("pnpm-lock.yaml", "lockfileVersion: 5.4")

	check := &DepsCheck{}
	pm := packageManager(check.Config, suite.tempDir)

	suite.Equal("pnpm", pm)
}

// TestDepsCheck_DetectPackageManager_ConfigOverride tests config override.
func (suite *DepsTestSuite) TestDepsCheck_DetectPackageManager_ConfigOverride() {
	suite.createTempFile("package.json", `{"name": "test", "version": "1.0.0"}`)
	suite.createTempFile("yarn.lock", "# yarn lockfile v1") // Would normally detect yarn

	check := &DepsCheck{
		Config: &config.NodeLanguageConfig{
			PackageManager: "pnpm",
		},
	}
	pm := packageManager(check.Config, suite.tempDir)

	suite.Equal("pnpm", pm) // Config override takes precedence
}

// TestParseAuditOutput_NPM6Format tests parsing npm 6 audit format.
func (suite *DepsTestSuite) TestParseAuditOutput_NPM6Format() {
	output := `{
  "metadata": {
    "vulnerabilities": {
      "total": 5,
      "low": 1,
      "moderate": 2,
      "high": 1,
      "critical": 1
    }
  }
}`
	count, err := parseAuditOutput(output, "npm")
	suite.NoError(err)
	suite.Equal(5, count)
}

// TestParseAuditOutput_NPM7Format tests parsing npm 7+ audit format.
func (suite *DepsTestSuite) TestParseAuditOutput_NPM7Format() {
	output := `{
  "vulnerabilities": {
    "lodash": {},
    "axios": {},
    "moment": {}
  }
}`
	count, err := parseAuditOutput(output, "npm")
	suite.NoError(err)
	suite.Equal(3, count)
}

// TestParseAuditOutput_NotAReport tests that output without a report is an error.
func (suite *DepsTestSuite) TestParseAuditOutput_NotAReport() {
	for _, pm := range []string{"npm", "pnpm", "yarn", "bun"} {
		for _, output := range []string{"", "error: something broke", npmNoLock, `{"type":"error","data":"offline"}`} {
			_, err := parseAuditOutput(output, pm)
			suite.Error(err, "%s: %q", pm, output)
		}
	}
	_, err := parseAuditOutput(`{}`, "npm")
	suite.Error(err)
}

// TestParseAuditOutput_Bun tests parsing bun's map of package to advisories.
func (suite *DepsTestSuite) TestParseAuditOutput_Bun() {
	count, err := parseAuditOutput(`{}`, "bun")
	suite.NoError(err)
	suite.Equal(0, count)

	count, err = parseAuditOutput(bunVulnerable, "bun")
	suite.NoError(err)
	suite.Equal(2, count)
}

// TestParseAuditOutput_PNPM tests pnpm's metadata, which has no total.
func (suite *DepsTestSuite) TestParseAuditOutput_PNPM() {
	count, err := parseAuditOutput(`{"metadata":{"vulnerabilities":{"info":0,"low":0,"moderate":1,"high":0,"critical":1}}}`, "pnpm")
	suite.NoError(err)
	suite.Equal(2, count)
}

// TestParseAuditOutput_NoVulnerabilities tests parsing output with no vulnerabilities.
func (suite *DepsTestSuite) TestParseAuditOutput_NoVulnerabilities() {
	output := `{
  "metadata": {
    "vulnerabilities": {
      "total": 0,
      "low": 0,
      "moderate": 0,
      "high": 0,
      "critical": 0
    }
  }
}`
	count, err := parseAuditOutput(output, "npm")
	suite.NoError(err)
	suite.Equal(0, count)
}

// TestParseYarnAudit tests parsing yarn audit NDJSON format.
func (suite *DepsTestSuite) TestParseYarnAudit() {
	output := `{"type":"auditAdvisory","data":{"advisory":{"id":1234}}}
{"type":"auditAdvisory","data":{"advisory":{"id":5678}}}
{"type":"auditSummary","data":{"vulnerabilities":{"total":2}}}`

	count, err := parseYarnAudit(output)
	suite.NoError(err)
	suite.Equal(2, count)
}

// TestParseYarnAudit_Clean tests a completed yarn audit without advisories.
func (suite *DepsTestSuite) TestParseYarnAudit_Clean() {
	count, err := parseAuditOutput(`{"type":"auditSummary","data":{"vulnerabilities":{}}}`, "yarn")
	suite.NoError(err)
	suite.Equal(0, count)
}

// TestParseYarnAudit_DuplicateAdvisories tests that duplicate advisories are counted once.
func (suite *DepsTestSuite) TestParseYarnAudit_DuplicateAdvisories() {
	output := `{"type":"auditAdvisory","data":{"advisory":{"id":1234}}}
{"type":"auditAdvisory","data":{"advisory":{"id":1234}}}
{"type":"auditAdvisory","data":{"advisory":{"id":5678}}}`

	count, err := parseYarnAudit(output)
	suite.NoError(err)
	suite.Equal(2, count) // Only 2 unique advisories
}

// TestDepsCheck_Run_NonExistentPath tests that DepsCheck handles non-existent paths.
func (suite *DepsTestSuite) TestDepsCheck_Run_NonExistentPath() {
	check := &DepsCheck{}

	result, err := check.Run(context.Background(), "/nonexistent/path/that/does/not/exist")

	suite.NoError(err)
	suite.False(result.Passed)
	suite.Equal(checker.Fail, result.Status)
	suite.Contains(result.Reason, "package.json not found")
}

// TestDepsTestSuite runs all the tests in the suite.
func TestDepsTestSuite(t *testing.T) {
	suite.Run(t, new(DepsTestSuite))
}
