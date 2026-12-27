// Package skills embeds the agent skills that ship with OpenTodo People, as OpenTodo's do. opentodo-people-cli teaches an
// agent the `otpe` command line (`otpe skill` prints it); opentodo-people-mcp teaches it the MCP server. Both are attached
// to each release as zips and copied into the Claude Code plugin under deploy/claude-plugin/.
package skills

import _ "embed"

// CLIName is the CLI skill's name in its frontmatter.
const CLIName = "opentodo-people-cli"

// CLI is skills/opentodo-people-cli/SKILL.md.
//
//go:embed opentodo-people-cli/SKILL.md
var CLI string

// MCPName is the MCP skill's name in its frontmatter.
const MCPName = "opentodo-people-mcp"

// MCP is skills/opentodo-people-mcp/SKILL.md.
//
//go:embed opentodo-people-mcp/SKILL.md
var MCP string
