// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"github.com/the-protobuf-project/mcp/protobuf/mcppb"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// optIn reports whether codemode.yaml sets methods_default: exclude, so a
// method reaches the sandbox only when it is marked.
func (c *Config) optIn() bool {
	return c.MethodsDefault == "exclude"
}

// selectsMethod reports whether a method that nothing excludes is in the
// sandbox. Under methods_default: exclude it must carry mcp.v1.tool, the
// marker protoc-gen-mcp's tools=annotated reads too, or be listed under
// methods with include: true, for protos that cannot be annotated.
//
// Only mcp.v1.tool marks a method: a codemode.v1.method revert or example
// describes a method that is exposed, so it must not expose one by itself.
func (cat *Catalog) selectsMethod(md protoreflect.MethodDescriptor, tool *mcppb.McpToolOptions) bool {
	if !cat.Config.optIn() {
		return true
	}
	return tool != nil || cat.Config.Methods[string(md.FullName())].Include
}
