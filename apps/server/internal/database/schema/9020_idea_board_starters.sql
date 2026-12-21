-- PostMovo: the Ideas board opens with Buffer's starter columns (To Do,
-- In Progress, Done). A row here says a workspace's board was already set up,
-- so columns its people delete do not come back.
CREATE TABLE idea_board_starters (
    workspace_id text PRIMARY KEY REFERENCES workspaces(id) ON DELETE CASCADE,
    created_at timestamp with time zone NOT NULL DEFAULT now()
);
