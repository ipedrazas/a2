// Package typescriptcheck provides code quality checks for TypeScript projects.
package typescriptcheck

import (
	"github.com/ipedrazas/a2/pkg/checker"
	"github.com/ipedrazas/a2/pkg/config"
)

// Register returns all TypeScript checks with their metadata.
func Register(cfg *config.Config) []checker.CheckRegistration {
	tsCfg := &cfg.Language.TypeScript

	// Get coverage threshold with fallback to global
	coverageThreshold := cfg.Coverage.Threshold
	if cfg.Language.TypeScript.CoverageThreshold > 0 {
		coverageThreshold = cfg.Language.TypeScript.CoverageThreshold
	}

	return []checker.CheckRegistration{
		{
			Checker: &ProjectCheck{},
			Meta: checker.CheckMeta{
				ID:          "typescript:project",
				Name:        "TypeScript Project",
				Description: "Verifies that tsconfig.json exists for proper TypeScript configuration.",
				Languages:   []checker.Language{checker.LangTypeScript},
				Critical:    true,
				Order:       100,
				Suggestion:  "Ensure tsconfig.json exists",
			},
		},
		{
			Checker: &BuildCheck{Config: tsCfg},
			Meta: checker.CheckMeta{
				ID:          "typescript:build",
				Speed:       checker.SpeedSlow,
				Name:        "TypeScript Build",
				Description: "Compiles the project to verify it builds without errors.",
				Languages:   []checker.Language{checker.LangTypeScript},
				Critical:    true,
				Order:       110,
				Suggestion:  "Fix build errors before continuing",
				Command:     "npm run build",
			},
		},
		{
			Checker: &TestsCheck{Config: tsCfg},
			Meta: checker.CheckMeta{
				ID:          "typescript:tests",
				Speed:       checker.SpeedSlow,
				Name:        "TypeScript Tests",
				Description: "Runs the test suite using the configured test runner to verify all tests pass.",
				Languages:   []checker.Language{checker.LangTypeScript},
				Critical:    true,
				Order:       120,
				Suggestion:  "Fix failing tests before continuing",
				Command:     "npm test",
			},
		},
		{
			Checker: &FormatCheck{Config: tsCfg},
			Meta: checker.CheckMeta{
				ID:          "typescript:format",
				Name:        "TypeScript Format",
				Description: "Checks if code is formatted according to prettier or biome standards.",
				Languages:   []checker.Language{checker.LangTypeScript},
				Critical:    false,
				Order:       200,
				Suggestion:  "Run formatter (prettier/biome) to format code",
				Command:     "npx prettier --check .",
			},
		},
		{
			Checker: &LintCheck{Config: tsCfg},
			Meta: checker.CheckMeta{
				ID:          "typescript:lint",
				Name:        "TypeScript Lint",
				Description: "Runs ESLint or biome to catch style and programming errors.",
				Languages:   []checker.Language{checker.LangTypeScript},
				Critical:    false,
				Order:       210,
				Suggestion:  "Fix linting issues",
				Command:     "npx eslint . --ext .ts,.tsx",
			},
		},
		{
			Checker: &TypeCheck{Config: tsCfg},
			Meta: checker.CheckMeta{
				ID:          "typescript:type",
				Speed:       checker.SpeedSlow,
				Name:        "TypeScript Type Check",
				Description: "Runs the TypeScript compiler to verify all types are correct.",
				Languages:   []checker.Language{checker.LangTypeScript},
				Critical:    true, // Type checking is critical for TypeScript
				Order:       215,
				Suggestion:  "Fix TypeScript type errors",
				Command:     "npx tsc --noEmit",
			},
		},
		{
			Checker: &CoverageCheck{Config: tsCfg, Threshold: coverageThreshold},
			Meta: checker.CheckMeta{
				ID:          "typescript:coverage",
				Speed:       checker.SpeedSlow,
				Name:        "TypeScript Coverage",
				Description: "Measures test coverage and verifies it meets the configured threshold.",
				Languages:   []checker.Language{checker.LangTypeScript},
				Critical:    false,
				Order:       220,
				Suggestion:  "Add more tests to improve coverage",
				Command:     "npx jest --coverage --coverageReporters=text-summary --passWithNoTests",
			},
		},
		{
			Checker: &DepsCheck{Config: tsCfg},
			Meta: checker.CheckMeta{
				ID:          "typescript:deps",
				Speed:       checker.SpeedSlow,
				Name:        "TypeScript Vulnerabilities",
				Description: "Scans dependencies for known vulnerabilities using npm/yarn/pnpm/bun audit.",
				Languages:   []checker.Language{checker.LangTypeScript},
				Critical:    false,
				Order:       230,
				Suggestion:  "Update dependencies to fix vulnerabilities",
				Command:     "npm audit --audit-level=high",
			},
		},
		{
			Checker: &LoggingCheck{},
			Meta: checker.CheckMeta{
				ID:          "typescript:logging",
				Name:        "TypeScript Logging",
				Description: "Checks for structured logging usage instead of console.log.",
				Languages:   []checker.Language{checker.LangTypeScript},
				Critical:    false,
				Order:       250,
				Suggestion:  "Consider using structured logging",
			},
		},
		{
			Checker: &DepsFreshnessCheck{Config: tsCfg},
			Meta: checker.CheckMeta{
				ID:          "typescript:deps_freshness",
				Speed:       checker.SpeedSlow,
				Name:        "TypeScript Dependency Freshness",
				Description: "Checks for outdated packages using npm/yarn/pnpm/bun outdated.",
				Languages:   []checker.Language{checker.LangTypeScript},
				Critical:    false,
				Order:       235,
				Suggestion:  "Run 'npm outdated' to review stale dependencies",
				Command:     "npm outdated --json",
			},
		},
		{
			Checker: &DeadcodeCheck{Config: tsCfg},
			Meta: checker.CheckMeta{
				ID:          "typescript:deadcode",
				Speed:       checker.SpeedSlow,
				Name:        "TypeScript Dead Code",
				Description: "Detects unused exports and dependencies using knip.",
				Languages:   []checker.Language{checker.LangTypeScript},
				Critical:    false,
				Order:       245,
				Suggestion:  "Remove unused exports and dependencies",
				Command:     "knip --no-progress",
			},
		},
	}
}
