package nodecheck

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/ipedrazas/a2/pkg/checker"
	"github.com/ipedrazas/a2/pkg/checkutil"
	"github.com/ipedrazas/a2/pkg/config"
	"github.com/ipedrazas/a2/pkg/safepath"
)

// DepsCheck scans for security vulnerabilities in Node.js dependencies.
type DepsCheck struct {
	Config *config.NodeLanguageConfig
}

// ID returns the unique identifier for this check.
func (c *DepsCheck) ID() string {
	return "node:deps"
}

// Name returns the human-readable name for this check.
func (c *DepsCheck) Name() string {
	return "Node Vulnerabilities"
}

// Run executes the dependency vulnerability check.
func (c *DepsCheck) Run(ctx context.Context, path string) (checker.Result, error) {
	rb := checkutil.NewResultBuilder(c, checker.LangNode)

	// Check if package.json exists
	if !safepath.Exists(path, "package.json") {
		return rb.Fail("package.json not found"), nil
	}

	pm := packageManager(c.Config, path)

	// Run security audit
	vulnCount, output, err := runAudit(ctx, rb, path, pm)
	if err != nil {
		return rb.WarnWithOutput(fmt.Sprintf("Security audit failed (%s audit): %v", pm, err), output), nil
	}

	if vulnCount > 0 {
		return rb.WarnWithOutput(fmt.Sprintf("%d %s found. Run: %s audit for details", vulnCount, checkutil.Pluralize(vulnCount, "vulnerability", "vulnerabilities"), pm), output), nil
	}

	return rb.Pass(fmt.Sprintf("No known vulnerabilities found (%s audit)", pm)), nil
}

// runAudit runs the security audit and returns the vulnerability count and output.
// It returns an error when the audit did not run to completion.
func runAudit(ctx context.Context, rb *checkutil.ResultBuilder, path, pm string) (int, string, error) {
	switch pm {
	case "yarn", "pnpm", "bun":
	default:
		pm = "npm"
	}

	res := rb.RunCommand(ctx, path, pm, "audit", "--json")
	count, err := parseAuditOutput(res.Stdout, pm)
	// Audits exit non-zero when they find vulnerabilities, but also when they
	// cannot run, so a non-zero exit is only trusted if there are findings.
	if err != nil || (count == 0 && !res.Success()) {
		return 0, res.CombinedOutput(), errors.New(checkutil.NodeCommandError(res))
	}
	return count, res.CombinedOutput(), nil
}

// AuditResult represents the npm and pnpm audit JSON output.
type AuditResult struct {
	Metadata *struct {
		Vulnerabilities struct {
			Total    int `json:"total"` // not reported by pnpm
			Info     int `json:"info"`
			Low      int `json:"low"`
			Moderate int `json:"moderate"`
			High     int `json:"high"`
			Critical int `json:"critical"`
		} `json:"vulnerabilities"`
	} `json:"metadata"`
	// npm 7+ format
	Vulnerabilities map[string]interface{} `json:"vulnerabilities"`
	// Set when the audit could not run, e.g. ENOLOCK
	Error json.RawMessage `json:"error"`
}

// parseAuditOutput parses the audit output and returns the vulnerability count.
// Output that is not a complete audit report is an error, never a zero count.
func parseAuditOutput(output, pm string) (int, error) {
	switch pm {
	case "yarn":
		return parseYarnAudit(output)
	case "bun":
		return parseBunAudit(output)
	}

	var report AuditResult
	if err := json.Unmarshal([]byte(output), &report); err != nil {
		return 0, fmt.Errorf("unexpected audit output: %w", err)
	}
	if report.Error != nil {
		return 0, fmt.Errorf("audit error: %s", report.Error)
	}
	if report.Metadata == nil && report.Vulnerabilities == nil {
		return 0, errors.New("audit output has no vulnerability report")
	}

	if report.Metadata != nil {
		v := report.Metadata.Vulnerabilities
		if v.Total > 0 {
			return v.Total, nil
		}
		if sum := v.Info + v.Low + v.Moderate + v.High + v.Critical; sum > 0 {
			return sum, nil
		}
	}
	return len(report.Vulnerabilities), nil
}

// parseBunAudit parses bun audit JSON output, a map of package name to its
// advisories. A clean audit prints {}.
func parseBunAudit(output string) (int, error) {
	var advisories map[string][]json.RawMessage
	if err := json.Unmarshal([]byte(output), &advisories); err != nil {
		return 0, fmt.Errorf("unexpected bun audit output: %w", err)
	}

	count := 0
	for _, found := range advisories {
		count += len(found)
	}
	return count, nil
}

// YarnAuditLine represents a line in yarn audit NDJSON output.
type YarnAuditLine struct {
	Type string `json:"type"`
	Data struct {
		Advisory struct {
			ID int `json:"id"`
		} `json:"advisory"`
		Resolution struct {
			ID int `json:"id"`
		} `json:"resolution"`
	} `json:"data"`
}

// parseYarnAudit parses yarn audit NDJSON output. A completed audit always ends
// with an auditSummary line, so output without one or any advisory is an error.
func parseYarnAudit(output string) (int, error) {
	advisories := make(map[int]bool)
	completed := false
	lines := bytes.Split([]byte(output), []byte("\n"))

	for _, line := range lines {
		if len(line) == 0 {
			continue
		}

		var auditLine YarnAuditLine
		if err := json.Unmarshal(line, &auditLine); err != nil {
			continue
		}

		if auditLine.Type == "auditSummary" {
			completed = true
		}
		if auditLine.Type == "auditAdvisory" {
			if auditLine.Data.Advisory.ID > 0 {
				advisories[auditLine.Data.Advisory.ID] = true
			}
		}
	}

	if !completed && len(advisories) == 0 {
		return 0, errors.New("yarn audit did not complete")
	}
	return len(advisories), nil
}
