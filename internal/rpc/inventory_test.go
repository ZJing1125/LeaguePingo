package rpc

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

func TestDesktopServiceInventoryHasAnExplicitMigrationOwner(t *testing.T) {
	// These methods need Electron window/update ownership in P2-P4.
	host := map[string]bool{}
	for _, name := range []string{"ToggleOverlay", "OverlayStatus", "AuxiliaryReady", "SetSidebarCollapsed", "HideOverlay", "SetOverlayPinned", "ConfigureCompanion", "ConfigureHold", "ConfigureShortcut", "UpdateStatus", "CheckForUpdates", "InstallUpdate", "CancelUpdate"} {
		host[name] = true
	}
	_, server := fixture(t)
	available := map[string]bool{}
	for path := range server.methods {
		if !strings.HasPrefix(path, "/api/v1/rpc/") {
			continue
		}
		available[path[strings.LastIndex(path, "/")+1:]] = true
	}
	count := 0
	for _, name := range []string{"appservice.go", "preferences.go", "performance.go"} {
		file, err := parser.ParseFile(token.NewFileSet(), filepath.Join("..", "..", name), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			method, ok := decl.(*ast.FuncDecl)
			if !ok || method.Recv == nil || !method.Name.IsExported() {
				continue
			}
			receiver, ok := method.Recv.List[0].Type.(*ast.StarExpr)
			if !ok {
				continue
			}
			typ, ok := receiver.X.(*ast.Ident)
			if !ok || typ.Name != "AppService" {
				continue
			}
			count++
			if !available[method.Name.Name] && !host[method.Name.Name] {
				t.Errorf("no migration owner: %s", method.Name.Name)
			}
		}
	}
	if count != 53 || len(available) != 44 {
		t.Fatalf("update migration inventory: desktop=%d, sidecar=%d", count, len(available))
	}
}
