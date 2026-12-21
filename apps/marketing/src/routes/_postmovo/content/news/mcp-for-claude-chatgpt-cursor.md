You can now connect your AI assistant to PostMovo [over MCP](/mcp). There is one URL to add, and you sign in with your browser. No API keys to copy around.

```text
https://app.postmovo.com/mcp
```

When you sign in, you choose how much the assistant may do. Read-only access lets it look at your channels, schedule and numbers. Full access also lets it create drafts, schedule posts and publish when you tell it to.

- [Claude](/agents/claude): open Customize › Connectors, choose Add custom connector and paste the URL.
- [ChatGPT](/agents/chatgpt): turn on Developer mode, then create a connection in ChatGPT Plugins. If it asks for a client ID, enter ChatGPT.
- [Cursor](/agents/cursor): add PostMovo to your mcp.json and connect it in Cursor’s MCP settings.
- [VS Code](/agents/vs-code): run MCP: Add Server, choose HTTP and paste the URL.

A good first check is to ask your assistant to “List my PostMovo workspaces”. If it answers with your workspace, you are connected.

We suggest starting with drafts. Ask the assistant to write and leave posts as drafts, then read them in PostMovo before anything is scheduled. Keep a person in the loop for every post that goes out. Setup guides for each assistant are in our docs.
