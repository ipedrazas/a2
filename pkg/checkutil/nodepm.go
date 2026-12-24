package checkutil

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/ipedrazas/a2/pkg/checker"
)

// DetectNodePackageManager determines which package manager a Node.js or
// TypeScript project uses. A non-empty override other than "auto" (the
// package_manager config value) wins; otherwise the lockfile decides, in the
// order pnpm > yarn > bun > npm. Bun writes a text bun.lock since 1.2 and wrote
// a binary bun.lockb before that.
func DetectNodePackageManager(path, override string) string {
	if override != "" && override != "auto" {
		return override
	}

	switch {
	case AnyExists(path, "pnpm-lock.yaml"):
		return "pnpm"
	case AnyExists(path, "yarn.lock"):
		return "yarn"
	case AnyExists(path, "bun.lock", "bun.lockb"):
		return "bun"
	default:
		return "npm"
	}
}

// nodeToolError is the error object npm and pnpm print with --json.
type nodeToolError struct {
	Code    string `json:"code"`
	Summary string `json:"summary"`
	Message string `json:"message"`
}

func (e nodeToolError) String() string {
	detail := e.Summary
	if detail == "" {
		detail = e.Message
	}
	if e.Code != "" && detail != "" {
		return e.Code + ": " + detail
	}
	return e.Code + detail
}

// NodeCommandError explains why a package manager command failed, preferring
// the structured error npm and pnpm print with --json over raw stderr.
func NodeCommandError(res *CommandResult) string {
	var report struct {
		Error   nodeToolError `json:"error"`
		Message string        `json:"message"`
	}
	if json.Unmarshal([]byte(res.Stdout), &report) == nil {
		if detail := report.Error.String(); detail != "" {
			return TruncateMessage(detail, 200)
		}
		if report.Message != "" {
			return TruncateMessage(report.Message, 200)
		}
	}
	// Join the lines so the reason stays on one line.
	if output := strings.Join(strings.Fields(ansi.Strip(res.Output())), " "); output != "" {
		return TruncateMessage(output, 200)
	}
	if res.Err != nil {
		return res.Err.Error()
	}
	return "no output"
}

// NodeOutdated runs `<pm> outdated` and builds the dependency freshness result.
// A command that fails is reported as a warning, never as "up to date".
func NodeOutdated(ctx context.Context, rb *ResultBuilder, path, pm string) checker.Result {
	args := []string{"outdated", "--json"}
	if pm == "bun" {
		args = []string{"outdated"} // bun outdated has no --json flag
	}
	res := rb.RunCommand(ctx, path, pm, args...)
	output := res.CombinedOutput()

	outdated, err := countNodeOutdated(res, pm)
	if err != nil {
		return rb.WarnWithOutput(fmt.Sprintf("%s outdated failed: %v", pm, err), output)
	}
	if outdated == 0 {
		return rb.PassWithOutput("All dependencies are up to date", output)
	}

	msg := PluralizeCount(outdated, "outdated package", "outdated packages")
	if outdated > 20 {
		return rb.WarnWithOutput(msg+". Run: "+pm+" outdated", output)
	}
	return rb.PassWithOutput(msg+". Run: "+pm+" update", output)
}

// countNodeOutdated counts the outdated packages reported by `<pm> outdated`.
func countNodeOutdated(res *CommandResult, pm string) (int, error) {
	if pm == "bun" {
		// Unlike npm and pnpm, bun exits 0 when packages are outdated.
		if !res.Success() {
			return 0, errors.New(NodeCommandError(res))
		}
		return countBunOutdated(res.Stdout), nil
	}

	count, err := countOutdatedJSON(res.Stdout)
	// npm and pnpm exit 1 when packages are outdated, so a non-zero exit is only
	// a failure when no package was reported.
	if err != nil || (count == 0 && !res.Success()) {
		return 0, errors.New(NodeCommandError(res))
	}
	return count, nil
}

// countOutdatedJSON parses npm/pnpm `outdated --json` output, a map of package
// name to an object, or to an array of objects when npm finds several copies:
// {"lodash": {"current": "1.0.0", "wanted": "1.1.0", "latest": "2.0.0"}, ...}
func countOutdatedJSON(output string) (int, error) {
	if strings.TrimSpace(output) == "" {
		return 0, nil
	}

	var packages map[string]json.RawMessage
	if err := json.Unmarshal([]byte(output), &packages); err != nil {
		return 0, err
	}
	for name, raw := range packages {
		if raw[0] != '{' && raw[0] != '[' {
			return 0, fmt.Errorf("unexpected value for %q", name)
		}
	}
	// {"error": {"code": ..., "summary": ...}} is a failure, unlike an entry for
	// the package that is really called "error".
	if raw, ok := packages["error"]; ok {
		var entry struct {
			nodeToolError
			Latest string `json:"latest"`
		}
		if json.Unmarshal(raw, &entry) == nil && entry.Latest == "" {
			return 0, errors.New(entry.String())
		}
	}
	return len(packages), nil
}

// countBunOutdated counts the package rows in the table `bun outdated` prints.
// Nothing but a version banner is printed when everything is up to date.
//
//	|-------------------------------------|
//	| Package  | Current | Update | Latest |
//	|----------|---------|--------|--------|
//	| minimist | 1.2.0   | 1.2.0  | 1.2.8  |
//	|-------------------------------------|
//
// Bun draws the borders with box characters instead when colors are enabled.
func countBunOutdated(output string) int {
	count := 0
	for _, line := range strings.Split(ansi.Strip(output), "\n") {
		line = strings.ReplaceAll(strings.TrimSpace(line), "│", "|")
		if !strings.HasPrefix(line, "|") || strings.HasPrefix(line, "|-") {
			continue
		}
		name := strings.TrimSpace(strings.SplitN(line, "|", 3)[1])
		if name != "" && name != "Package" {
			count++
		}
	}
	return count
}
