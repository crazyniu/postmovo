### Added

- Plans as Buffer's: Free (3 channels, X not included, 10 scheduled posts per channel, 1 scheduled thread, 1 user), Essentials and Team, priced per channel at $6 and $12 a month with lower rates from the 11th channel; yearly billing charges ten months.
- A 14-day Team trial that an admin starts from the plans, once. When it ends the organization is on Free again.
- "Change your plan" opens as a dialog from the usage card, a network the plan leaves out, or a full channel count.
- Channels past the plan's count, and X channels on Free, are locked: they stay connected and keep their posts, the sidebar marks them, and a post due on one fails with a billing reason until the plan covers it.

### Operators

- Set `POSTMOVO_PLANS=on` to sell plans and enforce their limits; without it the installation has no limits. Paid plans cannot be bought in the app yet: an instance admin sets one with `PUT /api/v1/workspaces/{id}/plan`.
