### Fixed

- MCP clients that sign in through a local callback, such as Claude Code, can authorize again: a loopback redirect address now matches the client's published metadata on any port, as RFC 8252 requires.
