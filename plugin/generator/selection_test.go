// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// sandboxWith generates the library example with codemode.yaml set to yaml
// and returns sandbox.d.ts, or the generation error.
func sandboxWith(t *testing.T, yaml string) (sandbox, errText string) {
	t.Helper()
	cfg := filepath.Join(t.TempDir(), "codemode.yaml")
	if err := os.WriteFile(cfg, []byte(yaml), 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := tryGenerateLibrary(t, "lang=typescript,config="+cfg)
	if err != nil {
		return "", err.Error()
	}
	for _, f := range res.GetFile() {
		if f.GetName() == "codemode/sandbox.d.ts" {
			return f.GetContent(), ""
		}
	}
	return "", ""
}

func TestMethodsDefaultExclude(t *testing.T) {
	sandbox, err := sandboxWith(t, `version: v1
methods_default: exclude
methods:
  library.v1.LibraryService.ListBooks:
    include: true
  library.v1.LibraryService.GetBook:
    exclude: true
`)
	if err != "" {
		t.Fatal(err)
	}
	// UpdateBook, DeleteBook and ArchiveShelf carry mcp.v1.tool; ListBooks is
	// included from codemode.yaml.
	for _, want := range []string{"updateBook(", "deleteBook(", "archiveShelf(", "listBooks("} {
		if !strings.Contains(sandbox, want) {
			t.Errorf("sandbox.d.ts lacks %s", want)
		}
	}
	// GetBook is marked but excluded; the others carry no mcp.v1.tool, and
	// CreateShelf's codemode.v1.method revert does not mark it.
	for _, unwanted := range []string{"getBook(", "createShelf(", "lendBook(", "listShelves(", "streamBooks("} {
		if strings.Contains(sandbox, unwanted) {
			t.Errorf("sandbox.d.ts has unmarked %s", unwanted)
		}
	}
}

func TestMethodsDefaultIncludeIsUnchanged(t *testing.T) {
	def, err := sandboxWith(t, "version: v1\n")
	if err != "" {
		t.Fatal(err)
	}
	explicit, err := sandboxWith(t, "version: v1\nmethods_default: include\n")
	if err != "" {
		t.Fatal(err)
	}
	if def != explicit || !strings.Contains(def, "createShelf(") {
		t.Error("methods_default: include must be the default and expose unmarked methods")
	}
}

// A marked method whose revert targets an unmarked one names the fix.
func TestMethodsDefaultExcludeHiddenRevertTarget(t *testing.T) {
	_, err := sandboxWith(t, `version: v1
methods_default: exclude
methods:
  library.v1.LibraryService.LendBook:
    include: true
`)
	if !strings.Contains(err, "ReturnBook is not in the sandbox") {
		t.Errorf("error = %q, want one saying ReturnBook is not in the sandbox", err)
	}
}

func TestMethodsDefaultRejectsBadValues(t *testing.T) {
	if _, err := sandboxWith(t, "version: v1\nmethods_default: none\n"); err == "" {
		t.Error("methods_default: none was accepted")
	}
	_, err := sandboxWith(t, "version: v1\nmethods:\n  library.v1.LibraryService.GetBook: {include: true, exclude: true}\n")
	if !strings.Contains(err, "both include and exclude") {
		t.Errorf("include and exclude together: err = %q", err)
	}
}
