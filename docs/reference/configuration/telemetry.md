# Measurement

PostMovo measures its website, its documentation and the way into the app with one Google Analytics 4 stream. There is no other product analytics and no error reporting service: failures go to the log of the server or the browser console.

- **Website and documentation:** `packages/telemetry/src/public-site.ts` holds the public measurement ID and works on `postmovo.com` only, so previews, local builds and copies of the repository never count.
- **App:** set `OPENPOST_GOOGLE_ANALYTICS_ID`. The browser reads it from `GET /api/v1/telemetry/config`. Only `/login`, `/register`, `/onboarding` and `/subscribe` are measured; the Google tag is switched off on every other page and is not even downloaded when a visit starts there. `sign_up` is sent when a new account opens onboarding, `begin_checkout` when the payment form opens on `/subscribe`; a payment in the plan dialog inside the app is not counted.
- **Consent:** visitors from the EEA, the United Kingdom and Switzerland, and those whose country Cloudflare's `/cdn-cgi/trace` does not tell, are asked first. Elsewhere analytics starts at once and can be turned off with **Cookies** in the website footer or **Cookie preferences** in the documentation. Do Not Track and Global Privacy Control always turn it off.

Google gets no user ID, no advertising signals and no query string except the `utm_` campaign parameters. Never add email addresses, names, post text, credentials or raw addresses to an event: `packages/telemetry/src/events.ts` lists the events and the properties they may carry, and everything else is dropped.

Any change to this boundary needs a matching change of the privacy policy.
