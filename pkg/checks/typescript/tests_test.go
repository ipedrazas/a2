package typescriptcheck

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/ipedrazas/a2/pkg/checker"
	"github.com/stretchr/testify/suite"
)

type TestsTestSuite struct {
	suite.Suite
	tempDir string
	check   *TestsCheck
}

func (s *TestsTestSuite) SetupTest() {
	dir, err := os.MkdirTemp("", "ts-tests-test-*")
	s.NoError(err)
	s.tempDir = dir
	s.check = &TestsCheck{}
}

func (s *TestsTestSuite) TearDownTest() {
	if s.tempDir != "" {
		_ = os.RemoveAll(s.tempDir)
	}
}

func (s *TestsTestSuite) writeFile(name, content string) {
	path := filepath.Join(s.tempDir, name)
	dir := filepath.Dir(path)
	if dir != s.tempDir {
		err := os.MkdirAll(dir, 0755)
		s.NoError(err)
	}
	err := os.WriteFile(path, []byte(content), 0644)
	s.NoError(err)
}

func (s *TestsTestSuite) TestID() {
	s.Equal("typescript:tests", s.check.ID())
}

func (s *TestsTestSuite) TestName() {
	s.Equal("TypeScript Tests", s.check.Name())
}

func (s *TestsTestSuite) TestRun_NoTsconfig() {
	result, err := s.check.Run(context.Background(), s.tempDir)

	s.NoError(err)
	s.False(result.Passed)
	s.Equal(checker.Fail, result.Status)
	s.Contains(result.Reason, "No tsconfig.json found")
}

func (s *TestsTestSuite) TestRun_ResultLanguage() {
	result, err := s.check.Run(context.Background(), s.tempDir)

	s.NoError(err)
	s.Equal(checker.LangTypeScript, result.Language)
}

func (s *TestsTestSuite) TestDetectTestRunner_Jest() {
	s.writeFile("jest.config.js", "module.exports = {}")
	runner := s.check.detectTestRunner(s.tempDir)
	s.Equal("jest", runner)
}

func (s *TestsTestSuite) TestDetectTestRunner_Vitest() {
	s.writeFile("vitest.config.ts", "export default {}")
	runner := s.check.detectTestRunner(s.tempDir)
	s.Equal("vitest", runner)
}

func (s *TestsTestSuite) TestDetectTestRunner_Mocha() {
	s.writeFile(".mocharc.json", "{}")
	runner := s.check.detectTestRunner(s.tempDir)
	s.Equal("mocha", runner)
}

func (s *TestsTestSuite) TestDetectTestRunner_NoRunner() {
	runner := s.check.detectTestRunner(s.tempDir)
	s.Equal("", runner)
}

func (s *TestsTestSuite) TestDetectPackageManager_Default() {
	pm := packageManager(s.check.Config, s.tempDir)
	s.Equal("npm", pm)
}

func (s *TestsTestSuite) TestBunTestArgs() {
	s.Equal([]string{"test"}, bunTestArgs(s.tempDir))

	s.writeFile("package.json", `{"scripts": {"build": "tsc"}}`)
	s.Equal([]string{"test"}, bunTestArgs(s.tempDir))

	s.writeFile("package.json", `{"scripts": {"test": "node --test"}}`)
	s.Equal([]string{"run", "test"}, bunTestArgs(s.tempDir))
}

func TestTestsTestSuite(t *testing.T) {
	suite.Run(t, new(TestsTestSuite))
}
