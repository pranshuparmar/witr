## witr mcp

Let an AI app ask witr, over the Model Context Protocol (MCP)

### Synopsis

witr mcp is an MCP server: an AI app starts it and asks it why something is running, or isn't, and it answers with witr's JSON. You add it to the app's settings once, rather than run it yourself.

It offers three tools. explain is witr for one port, PID, name, file or container, list is witr all with its filters, and down is witr down. All of them only read: nothing can be stopped or changed through it, and it never shows environment variables. The app sees processes' command lines, which can hold secrets, as witr --json shows them.

It talks over its input and output, opens no port, and has the rights of the user who runs the app. To ask another machine that has witr, let the app start it there through ssh.

```
witr mcp [flags]
```

### Examples

```

  # Add it to Claude Code
  claude mcp add witr -- witr mcp

  # Add a server you reach over ssh, under its own name
  claude mcp add web1 -- ssh web1 witr mcp

  # Most other apps take the same thing as JSON in their settings
  {"mcpServers": {"witr": {"command": "witr", "args": ["mcp"]}}}

  # Explain a process named "mcp"
  witr -- mcp

```

### Options

```
  -h, --help   help for mcp
```

### SEE ALSO

* [witr](witr.md)	 - Why is this running?

