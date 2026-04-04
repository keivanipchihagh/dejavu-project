# dejavu-project

[![CI](https://github.com/keivanipchihagh/dejavu-project/actions/workflows/ci.yaml/badge.svg)](https://github.com/keivanipchihagh/dejavu-project/actions/workflows/ci.yaml)

## Table of Content

- [Agentic Coding](#agentic-coding)
- [License](#license)

### Agentic Coding

To enable connectivity with GitHub MCP servers, create the files `.cursor/mcp.json` (for Cursor) and `.claude/mcp.json` (for Claude):
```
{
  "mcpServers": {
    "github": {
      "url": "https://api.githubcopilot.com/mcp/",
      "headers": {
        "Authorization": "Bearer GITHUB_PAT"
      }
    }
  }
}
```

> NOTE: Only select the tools essential for your current context to maintain clarity.

## License
This project is **proprietary** and **closed-source**. It is not licensed for public use. See [LICENSE](LICENSE).
