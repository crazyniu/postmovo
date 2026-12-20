-- PostMovo, as Zernio: an API customer's own ID for a workspace, such as the
-- ID of their customer it serves. Unique within the organization so it can be
-- used to find the workspace.
CREATE TABLE workspace_external_ids (
    workspace_id text PRIMARY KEY REFERENCES workspaces(id) ON DELETE CASCADE,
    organization_id text NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    external_id text NOT NULL CHECK (length(external_id) BETWEEN 1 AND 200),
    updated_at timestamp with time zone NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX workspace_external_ids_org_idx ON workspace_external_ids (organization_id, external_id);
