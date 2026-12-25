# @postmovo/n8n-nodes-postmovo

Official n8n community node for PostMovo. The package is MIT licensed and calls the normal PostMovo REST API with API tokens.

It runs on your own n8n server with Node.js 22.22 or newer.

## Install

n8n 3.0 and later install only community nodes that n8n has reviewed, and the review of this one is not done yet. Start your server with `N8N_UNVERIFIED_PACKAGES_ENABLED=true`; without it, n8n answers that the package "is not vetted for installation".

Then open **Settings > Community nodes** in n8n, select **Install** and enter `@postmovo/n8n-nodes-postmovo`.

On n8n Cloud, call the PostMovo API with n8n's HTTP Request node instead: [without the node](https://postmovo.com/docs/automate/n8n#without-the-node).

## Credentials

In PostMovo, open **API keys** and choose **Create key**. For workflows that create posts, keep the permission **Read and write** and leave **Access to all workspaces** off. Name the key after the workflow. See [API keys](https://postmovo.com/docs/automate/authentication).

In n8n, set:

- **Base URL**: `https://api.postmovo.com`. Do not add a path such as `/v1`.
- **API Token**: the PostMovo API key.

## Actions

The node exposes a curated automation surface generated from PostMovo's canonical OpenAPI `x-openpost-automation` metadata:

- Workspace: Get Many
- Account: Get Many, Get Destination Options, Get Provider Readiness
- Channel Group: Get, Get Many
- Posting Schedule: Get Next Available Slot
- Media: Get Many, Upload Binary
- Post: Create, Get, Get Many, Update, Set Variants, Validate, Schedule, Cancel, Publish Now, Retry Failed Variants, Get Events
- Job: Get

Create, Schedule, and Publish Now are separate operations. Creating a post never publishes as a hidden side effect.

## With an AI Agent

Add the node to the **Tool** input of n8n's AI Agent. You choose the action and which fields the agent fills in; an agent with **Post: Create** can write drafts, but not publish them. Add the node once for each action the agent may take. **Media: Upload Binary** does not work there, because n8n hands files to nodes, not to tools.

## Triggers

This release does not ship a PostMovo-specific trigger. Use n8n's Webhook or Schedule Trigger nodes where they fit.

## Reliability and safety

- Write actions send an `Idempotency-Key`. If you leave it blank, the node uses the n8n execution ID, action, and input item index.
- Read actions retry transient network, `429`, `502`, `503`, and `504` failures.
- Write actions retry only when an idempotency key is present.
- Errors include PostMovo `X-Request-ID` when the server returns it.
- A date and time without an offset, as from n8n's date picker, means the time zone of the workflow.
- Multiple input items preserve n8n item linking and support continue-on-fail.
- Binary upload creates a PostMovo upload session, uploads bytes to the returned target with only target headers, then completes the session through authenticated PostMovo REST. The PostMovo bearer token is never sent to storage upload URLs.

## Contract report

See [`docs/selected-contract-report.md`](docs/selected-contract-report.md) for the generated action list and known catalog metadata gaps.

## Workflow examples

- [`examples/list-workspaces.json`](examples/list-workspaces.json) checks the connection and lists accessible workspaces.
- [`examples/create-draft.json`](examples/create-draft.json) creates a draft from each incoming item. It does not schedule or publish anything.

Import an example into n8n, select your PostMovo credential, and replace each placeholder workspace ID or input value before running it.
