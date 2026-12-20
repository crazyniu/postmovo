### Fixed

- A channel whose sign-in expired or was withdrawn now shows Requires refreshing in Settings, a warning in the sidebar, and the reconnect banner on Publish, even before someone disconnects it. Accounts in the API carry `needs_reconnect` for this state.
