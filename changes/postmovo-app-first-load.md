### Fixed

- The PostMovo app opens faster: its files come from Cloudflare near the visitor instead of the server, and a signed-out visit to the app's root goes straight to the sign-in page. Signed-in pages fetch the interface texts as two files instead of several hundred, and only in the language you use.
