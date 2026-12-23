# @postmovo/n8n-nodes-postmovo

Official n8n community node for PostMovo. The package is MIT licensed and calls the normal PostMovo `/api/v1` REST API with API tokens.

It needs Node.js 22.22 or newer.

## Install

In n8n, open **Settings > Community nodes**, select **Install** and enter `@postmovo/n8n-nodes-postmovo`.

## Credentials

In PostMovo, open **Settings → API** and choose **New key**. For workflows that create posts, choose **REST API read and change** and **This workspace only**, and name the key after the workflow. See [API keys](https://postmovo.com/docs/automate/authentication).

In n8n, set:

- **Base URL**: `https://app.postmovo.com`. Do not include `/api` or `/api/v1`.
- **API Token**: the PostMovo API key.

## Actions

The node exposes a curated automation surface generated from PostMovo's canonical OpenAPI `x-openpost-automation` metadata:

- Workspace: Get Many
- Account: Get Many, Get Destination Options, Get Provider Readiness
- Social Set: Get, Get Many
- Posting Schedule: Get Next Available Slot
- Media: Get Many, Upload Binary
- Post: Create, Get, Get Many, Update, Set Variants, Validate, Schedule, Cancel, Publish Now, Retry Failed Variants, Get Events
- Job: Get

Create, Schedule, and Publish Now are separate operations. Creating a post never publishes as a hidden side effect.

## Triggers

This release does not ship a PostMovo-specific trigger. Use n8n's Webhook or Schedule Trigger nodes where they fit.

## Reliability and safety

- Write actions send an `Idempotency-Key`. If you leave it blank, the node uses the n8n execution ID, action, and input item index.
- Read actions retry transient network, `429`, `502`, `503`, and `504` failures.
- Write actions retry only when an idempotency key is present.
- Errors include PostMovo `X-Request-ID` when the server returns it.
- Multiple input items preserve n8n item linking and support continue-on-fail.
- Binary upload creates a PostMovo upload session, uploads bytes to the returned target with only target headers, then completes the session through authenticated PostMovo REST. The PostMovo bearer token is never sent to storage upload URLs.

## Contract report

See [`docs/selected-contract-report.md`](docs/selected-contract-report.md) for the generated action list and known catalog metadata gaps.

## Workflow examples

- [`examples/list-workspaces.json`](examples/list-workspaces.json) checks the connection and lists accessible workspaces.
- [`examples/create-draft.json`](examples/create-draft.json) creates a draft from each incoming item. It does not schedule or publish anything.

Import an example into n8n, select your PostMovo credential, and replace each placeholder workspace ID or input value before running it.
