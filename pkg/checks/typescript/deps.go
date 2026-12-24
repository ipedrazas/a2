package typescriptcheck

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/ipedrazas/a2/pkg/checker"
	"github.com/ipedrazas/a2/pkg/checkutil"
	"github.com/ipedrazas/a2/pkg/config"
	"github.com/ipedrazas/a2/pkg/safepath"
)

// DepsCheck checks for dependency vulnerabilities.
type DepsCheck struct {
	Config *config.TypeScriptLanguageConfig
}

func (c *DepsCheck) ID() string   { return "typescript:deps" }
func (c *DepsCheck) Name() string { return "TypeScript Vulnerabilities" }

// Run checks for dependency vulnerabilities.
func (c *DepsCheck) Run(ctx context.Context, path string) (checker.Result, error) {
	rb := checkutil.NewResultBuilder(c, checker.LangTypeScript)

	// Check for package.json
	if !safepath.Exists(path, "package.json") {
		return rb.Fail("No package.json found"), nil
	}

	// Detect package manager
	pm := packageManager(c.Config, path)

	// Check for vulnerability scanning tools
	var tools []string

	// Check for Snyk
	if c.hasSnyk(path) {
		tools = append(tools, "Snyk")
	}

	// Check for Dependabot
	if safepath.Exists(path, ".github/dependabot.yml") || safepath.Exists(path, ".github/dependabot.yaml") {
		tools = append(tools, "Dependabot")
	}

	// Check for Renovate
	if safepath.Exists(path, "renovate.json") || safepath.Exists(path, ".renovaterc") ||
		safepath.Exists(path, ".renovaterc.json") {
		tools = append(tools, "Renovate")
	}

	configured := ""
	if len(tools) > 0 {
		configured = "; configured: " + strings.Join(tools, ", ")
	}

	res := runAudit(ctx, rb, path, pm)
	output := res.CombinedOutput()
	switch classifyAudit(res) {
	case auditClean:
		return rb.Pass("No known vulnerabilities found" + configured), nil
	case auditMinor:
		return rb.Pass("Low/moderate vulnerabilities found (run audit for details)" + configured), nil
	case auditSevere:
		return rb.WarnWithOutput(fmt.Sprintf("High/critical vulnerabilities found. Run: %s audit for details%s", pm, configured), output), nil
	default:
		// A configured scanner does not make up for an audit that did not run.
		return rb.WarnWithOutput(fmt.Sprintf("Security audit failed (%s audit): %s%s", pm, checkutil.NodeCommandError(res), configured), output), nil
	}
}

// hasSnyk checks if Snyk is configured.
func (c *DepsCheck) hasSnyk(path string) bool {
	if safepath.Exists(path, ".snyk") {
		return true
	}

	// Check CI configs for snyk
	ciFiles := []string{
		".github/workflows/ci.yml", ".github/workflows/ci.yaml",
		".github/workflows/security.yml", ".github/workflows/security.yaml",
	}
	for _, ciFile := range ciFiles {
		if content, err := safepath.ReadFile(path, ciFile); err == nil {
			if strings.Contains(strings.ToLower(string(content)), "snyk") {
				return true
			}
		}
	}

	return false
}

// runAudit runs the package manager's audit command.
func runAudit(ctx context.Context, rb *checkutil.ResultBuilder, path, pm string) *checkutil.CommandResult {
	switch pm {
	case "yarn":
		return rb.RunCommand(ctx, path, "yarn", "audit", "--summary")
	case "pnpm":
		return rb.RunCommand(ctx, path, "pnpm", "audit")
	case "bun":
		return rb.RunCommand(ctx, path, "bun", "audit", "--audit-level=high")
	default:
		return rb.RunCommand(ctx, path, "npm", "audit", "--audit-level=high")
	}
}

type auditOutcome int

const (
	auditFailed auditOutcome = iota // the audit did not run to completion
	auditClean
	auditMinor  // only low or moderate vulnerabilities
	auditSevere // high or critical vulnerabilities
)

// auditSummaryRegexp matches the count every package manager prints once an
// audit has found something, e.g. "3 vulnerabilities (1 high, 2 critical)" or
// "1 high severity vulnerability".
var auditSummaryRegexp = regexp.MustCompile(`(?im)^\s*[1-9]\d* (?:\w+ severity )?vulnerabilit`)

// classifyAudit interprets an audit run. The exit code is non-zero both when
// vulnerabilities are found and when the audit cannot run (e.g. no lockfile),
// so findings are only assumed when the output has a summary of them.
func classifyAudit(res *checkutil.CommandResult) auditOutcome {
	if res.Success() {
		return auditClean
	}

	output := ansi.Strip(res.CombinedOutput())
	if !auditSummaryRegexp.MatchString(output) {
		return auditFailed
	}

	lower := strings.ToLower(output)
	if strings.Contains(lower, "critical") || strings.Contains(lower, "high") {
		return auditSevere
	}
	return auditMinor
}
