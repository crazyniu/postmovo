### Added

- API: store your own ID on a workspace, such as the ID of the customer it serves, with `PUT /workspaces/{id}/external-id`, and find the workspace by it with `GET /workspaces/by-external-id`. The ID is unique within an organization; admins set it, and anyone who can open the workspace can find it.
