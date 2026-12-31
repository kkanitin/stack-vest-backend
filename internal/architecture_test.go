// Package internal holds no production code of its own. This test enforces the
// layer rules described in docs/architecture.md.
package internal

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const (
	modulePath = "github.com/kanitin/stackvest/backend/"

	ginPath   = "github.com/gin-gonic/gin"
	pgxPath   = "github.com/jackc/pgx"
	redisPath = "github.com/redis/go-redis"
)

// forbiddenImports maps each layer to the import path prefixes it must not
// use. Module-local paths are relative to the module root. The domain layer has
// an allowlist instead (see importAllowed).
var forbiddenImports = map[string][]string{
	"internal/usecase":        {"internal/delivery", "internal/repository", "internal/infrastructure", ginPath, pgxPath, redisPath},
	"internal/repository":     {"internal/usecase", "internal/delivery"},
	"internal/infrastructure": {"internal/usecase", "internal/delivery"},
	"internal/delivery":       {"internal/repository", "internal/infrastructure", pgxPath},
	"pkg":                     {"internal"},
}

// importExceptions lists deliberate rule breaks: file → allowed import prefix.
var importExceptions = map[string]string{
	// The health handler reports pgxpool stats, which have no domain equivalent.
	"internal/delivery/http/handler/health.go":      pgxPath,
	"internal/delivery/http/handler/health_test.go": pgxPath,
}

// importAllowed reports whether file (slash-separated, relative to the module
// root) may import importPath.
func importAllowed(file, importPath string) bool {
	path := strings.TrimPrefix(importPath, modulePath)

	if exception, ok := importExceptions[file]; ok && hasPathPrefix(path, exception) {
		return true
	}
	if hasPathPrefix(file, "internal/domain") {
		return hasPathPrefix(path, "internal/domain") || (path == importPath && isStdlib(path))
	}
	for layer, forbidden := range forbiddenImports {
		if hasPathPrefix(file, layer) {
			return !slices.ContainsFunc(forbidden, func(prefix string) bool {
				return hasPathPrefix(path, prefix)
			})
		}
	}
	return true
}

// hasPathPrefix matches whole path segments, so "pkg" does not match "pkgs/x".
func hasPathPrefix(path, prefix string) bool {
	return path == prefix || strings.HasPrefix(path, prefix+"/")
}

// isStdlib relies on third-party module paths starting with a dotted host name.
func isStdlib(importPath string) bool {
	first, _, _ := strings.Cut(importPath, "/")
	return !strings.Contains(first, ".")
}

func TestLayerImports(t *testing.T) {
	const root = ".." // tests run in internal/
	checked := 0

	for _, dir := range []string{"internal", "pkg"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || filepath.Ext(path) != ".go" {
				return nil
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			file := filepath.ToSlash(rel)

			parsed, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if err != nil {
				return err
			}
			checked++
			for _, spec := range parsed.Imports {
				importPath, err := strconv.Unquote(spec.Path.Value)
				if err != nil {
					return err
				}
				if !importAllowed(file, importPath) {
					t.Errorf("%s must not import %s (see docs/architecture.md)", file, strings.TrimPrefix(importPath, modulePath))
				}
			}
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", dir, err)
		}
	}

	if checked == 0 {
		t.Fatal("no Go files checked")
	}
}

func TestImportAllowed(t *testing.T) {
	tests := []struct {
		name       string
		file       string
		importPath string
		want       bool
	}{
		{"domain → stdlib", "internal/domain/stock/stock.go", "encoding/json", true},
		{"domain → domain", "internal/domain/goal/goal.go", modulePath + "internal/domain/user", true},
		{"domain → pkg", "internal/domain/goal/goal.go", modulePath + "pkg/logger", false},
		{"domain → third party", "internal/domain/goal/goal.go", "go.uber.org/zap", false},
		{"usecase → domain", "internal/usecase/goal/goal.go", modulePath + "internal/domain/goal", true},
		{"usecase → pkg", "internal/usecase/goal/goal.go", modulePath + "pkg/cache", true},
		{"usecase → infrastructure", "internal/usecase/goal/goal.go", modulePath + "internal/infrastructure/fmp", false},
		{"usecase → repository", "internal/usecase/goal/goal.go", modulePath + "internal/repository/goal", false},
		{"usecase → delivery", "internal/usecase/goal/goal.go", modulePath + "internal/delivery/http/response", false},
		{"usecase → gin", "internal/usecase/goal/goal.go", ginPath, false},
		{"usecase → pgx subpackage", "internal/usecase/goal/goal.go", pgxPath + "/v5/pgxpool", false},
		{"usecase → redis", "internal/usecase/goal/goal.go", redisPath + "/v9", false},
		{"repository → pgx", "internal/repository/goal/goal.go", pgxPath + "/v5", true},
		{"repository → usecase", "internal/repository/goal/goal.go", modulePath + "internal/usecase/goal", false},
		{"infrastructure → delivery", "internal/infrastructure/fmp/client.go", modulePath + "internal/delivery/http/response", false},
		{"handler → usecase", "internal/delivery/http/handler/goal.go", modulePath + "internal/usecase/goal", true},
		{"handler → infrastructure", "internal/delivery/http/handler/goal.go", modulePath + "internal/infrastructure/fmp", false},
		{"handler → repository", "internal/delivery/http/handler/goal.go", modulePath + "internal/repository/goal", false},
		{"handler → pgx", "internal/delivery/http/handler/goal.go", pgxPath + "/v5/pgxpool", false},
		{"health handler → pgx", "internal/delivery/http/handler/health.go", pgxPath + "/v5/pgxpool", true},
		{"health handler → repository", "internal/delivery/http/handler/health.go", modulePath + "internal/repository/goal", false},
		{"pkg → pkg", "pkg/logger/logger.go", modulePath + "pkg/requestid", true},
		{"pkg → internal", "pkg/logger/logger.go", modulePath + "internal/domain/user", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := importAllowed(tc.file, tc.importPath); got != tc.want {
				t.Errorf("importAllowed(%q, %q) = %v, want %v", tc.file, tc.importPath, got, tc.want)
			}
		})
	}
}
