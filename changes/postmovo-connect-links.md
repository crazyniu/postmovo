### Changed

- API customers can create hosted connect links (`POST /connect-links`): their end user connects a social account to the customer's workspace on PostMovo's page without a PostMovo login, chooses pages or channels when the network asks, and returns to the customer's `return_url` with `connect_link_id`, `status` and `account_ids`. Links work for 30 minutes and once. `GET /connect-links/{id}` shows the result, and workspace webhooks can subscribe to `connection.completed`.
