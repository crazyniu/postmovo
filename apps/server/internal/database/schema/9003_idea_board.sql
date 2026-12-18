-- PostMovo: Buffer's Ideas board over Scratchpad. Groups are the board's
-- columns; an idea without a placement sits in Unassigned. Deleting a group
-- sends its ideas back to Unassigned; deleting an idea drops its placement.
CREATE TABLE idea_groups (
    id text PRIMARY KEY,
    workspace_id text NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    name text NOT NULL CHECK (length(name) BETWEEN 1 AND 100),
    position integer NOT NULL,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    updated_at timestamp with time zone NOT NULL DEFAULT now(),
    UNIQUE (id, workspace_id)
);
CREATE INDEX idea_groups_workspace_idx ON idea_groups (workspace_id, position);

CREATE TABLE idea_placements (
    item_id text PRIMARY KEY,
    workspace_id text NOT NULL,
    group_id text NOT NULL,
    position integer NOT NULL,
    FOREIGN KEY (item_id, workspace_id) REFERENCES scratchpad_items(id, workspace_id) ON DELETE CASCADE,
    FOREIGN KEY (group_id, workspace_id) REFERENCES idea_groups(id, workspace_id) ON DELETE CASCADE
);
CREATE INDEX idea_placements_group_idx ON idea_placements (group_id, position);
