### Added

- Essentials and Team can be bought by card: pick a plan and a number of channels, see the total with tax, and pay on the new Subscribe page.
- Settings, Plans and billing changes the plan, the number of channels or the billing period with the cost shown first, cancels or keeps a subscription, updates the payment method and lists invoices.

### Operators

- Selling plans needs a Paddle account and the four `OPENPOST_PADDLE_*` settings; `scripts/paddle-catalog.mjs` creates the products, prices and webhook. Without them the plan dialog keeps saying that paid plans open at launch.
