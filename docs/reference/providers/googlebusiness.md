---
description: What Google Business Profile needs before people can connect it, and what the adapter publishes.
---

# Google Business Profile

Google must approve the Business Profile APIs for your own Google Cloud project. It enables Local Posts (`mybusiness.googleapis.com`) only after an access request is approved; until then a project gets `SERVICE_DISABLED`, even with the Business Information and Account Management APIs on. Approval can take days.

## What it does

- OAuth connection, token refresh and revocation
- Finds the verified locations of every account in the grant
- Publishes STANDARD, EVENT and OFFER posts and follows each one until Google shows or rejects it
- Reads analytics of a location

## Rules

PostMovo lists locations where Google confirms ownership with `metadata.hasVoiceOfMerchant`. If Google explicitly disallows local posts, the location remains eligible for reviews only. The summary supports at most 1500 characters. At most one JPEG or PNG photo is attached by public HTTPS URL, and Google fetches the bytes itself, so the Google-compatible derivative must stay alive until moderation finishes. EVENT posts require an event title of at most 58 characters plus a start date; OFFER posts additionally require a coupon code or redemption URL and carry no call-to-action button because Google ignores it on that type. Call-to-action buttons on STANDARD and EVENT posts use Book, Order, Shop, Learn more, Sign up, or Call.

Every created post reconciles through a durable reference until Google reports LIVE, stays pending through PROCESSING and SCHEDULED states without replaying the write, and settles rejected posts as terminal. Location analytics require a separate analytics readiness record, the Business Profile Performance API and `business.manage`. PostMovo sums daily values into one total per metric and stores the reporting period. It does not retain individual daily values. Local posts have no per-post insights.

Use the [provider application configuration guide](../configuration/provider-applications.md) for the settings.
