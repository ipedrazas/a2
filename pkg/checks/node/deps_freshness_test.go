package nodecheck

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/ipedrazas/a2/pkg/checker"
	"github.com/stretchr/testify/suite"
)

type DepsFreshnessCheckTestSuite struct {
	suite.Suite
	tempDir string
}

func (s *DepsFreshnessCheckTestSuite) SetupTest() {
	var err error
	s.tempDir, err = os.MkdirTemp("", "deps-freshness-node-test-*")
	s.Require().NoError(err)
}

func (s *DepsFreshnessCheckTestSuite) TearDownTest() {
	_ = os.RemoveAll(s.tempDir)
}

func (s *DepsFreshnessCheckTestSuite) TestIDAndName() {
	check := &DepsFreshnessCheck{}
	s.Equal("node:deps_freshness", check.ID())
	s.Equal("Node Dependency Freshness", check.Name())
}

func (s *DepsFreshnessCheckTestSuite) TestNoPackageJSON() {
	check := &DepsFreshnessCheck{}
	result, err := check.Run(context.Background(), s.tempDir)

	s.NoError(err)
	s.Equal(checker.Fail, result.Status)
	s.Contains(result.Reason, "package.json")
}

func (s *DepsFreshnessCheckTestSuite) TestDetectPackageManager() {
	err := os.WriteFile(filepath.Join(s.tempDir, "package.json"), []byte(`{"name":"test"}`), 0644)
	s.Require().NoError(err)

	check := &DepsFreshnessCheck{}
	s.Equal("npm", packageManager(check.Config, s.tempDir))

	// With yarn.lock
	err = os.WriteFile(filepath.Join(s.tempDir, "yarn.lock"), []byte(""), 0644)
	s.Require().NoError(err)
	s.Equal("yarn", packageManager(check.Config, s.tempDir))
}

func TestDepsFreshnessCheckTestSuite(t *testing.T) {
	suite.Run(t, new(DepsFreshnessCheckTestSuite))
}
