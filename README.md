# dejavu-project

[![CI](https://github.com/keivanipchihagh/dejavu-project/actions/workflows/ci.yaml/badge.svg)](https://github.com/keivanipchihagh/dejavu-project/actions/workflows/ci.yaml)

### Agentic Coding

#### Setup GitHub MCPs
Features are implemented based on GitHub issues. In order for agents to access Issues, Add GitHub PAT:

##### Claude Setup:
```
claude mcp add --transport http github https://api.githubcopilot.com/mcp/ --header "Authorization: Bearer PAT"
```

##### Cursor Setup:
Create the following file `.cursor/mcp.json`:
```
{
    "mcpServers": {
      "github": {
        "url": "https://api.githubcopilot.com/mcp/",
        "headers": {
          "Authorization": "Bearer PAT"
        }
      }
    }
  }
```
