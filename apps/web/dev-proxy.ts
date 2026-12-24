export function devProxy(backend: string = 'http://localhost:8080') {
	return {
		'/api': { target: backend, changeOrigin: false, timeout: 120_000, proxyTimeout: 120_000 },
		'^/media/[^/]+': { target: backend },
		'^/avatars/[^/]+': { target: backend },
		// AI tools find the MCP server and its sign-in on the app's own address.
		'^/mcp(/|\\?|$)': { target: backend },
		'^/oauth/(token|revoke|register)': { target: backend },
		'^/\\.well-known/(oauth|mcp)': { target: backend }
	};
}
