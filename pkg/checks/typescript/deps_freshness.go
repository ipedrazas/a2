package typescriptcheck

import (
	"context"

	"github.com/ipedrazas/a2/pkg/checker"
	"github.com/ipedrazas/a2/pkg/checkutil"
	"github.com/ipedrazas/a2/pkg/config"
	"github.com/ipedrazas/a2/pkg/safepath"
)

// DepsFreshnessCheck detects outdated TypeScript/Node.js dependencies.
type DepsFreshnessCheck struct {
	Config *config.TypeScriptLanguageConfig
}

func (c *DepsFreshnessCheck) ID() string   { return "typescript:deps_freshness" }
func (c *DepsFreshnessCheck) Name() string { return "TypeScript Dependency Freshness" }

func (c *DepsFreshnessCheck) Run(ctx context.Context, path string) (checker.Result, error) {
	rb := checkutil.NewResultBuilder(c, checker.LangTypeScript)

	if !safepath.Exists(path, "package.json") {
		return rb.Fail("package.json not found"), nil
	}

	return checkutil.NodeOutdated(ctx, rb, path, packageManager(c.Config, path)), nil
}
