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

## TODO

### Candlestick API

- **Pagination for `List`**: The candlestick `List` query has a hard `LIMIT 1000` with no pagination. For fine-grained intervals over long time ranges (e.g. 1m candles over a week = 10,080 rows), results are silently truncated. Add `limit`/`offset` parameters or enforce a max time-range per interval at the handler level, and return a `has_more` flag or total count so callers know when results are incomplete.

## License
This project is **proprietary** and **closed-source**. It is not licensed for public use. See [LICENSE](LICENSE).
