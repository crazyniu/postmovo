-- PostMovo: Buffer's tags. Workspace labels with a colour, put on posts and
-- ideas. Composite keys keep a tag and what it labels in one workspace;
-- deleting a tag, post or idea drops its assignments.
CREATE TABLE content_tags (
    id text PRIMARY KEY,
    workspace_id text NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    name text NOT NULL CHECK (length(name) BETWEEN 1 AND 50),
    normalized_name text NOT NULL,
    color text NOT NULL,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    UNIQUE (id, workspace_id),
    UNIQUE (workspace_id, normalized_name)
);

CREATE TABLE publication_tags (
    publication_id text NOT NULL,
    tag_id text NOT NULL,
    workspace_id text NOT NULL,
    PRIMARY KEY (publication_id, tag_id),
    FOREIGN KEY (publication_id, workspace_id) REFERENCES publications(id, workspace_id) ON DELETE CASCADE,
    FOREIGN KEY (tag_id, workspace_id) REFERENCES content_tags(id, workspace_id) ON DELETE CASCADE
);
CREATE INDEX publication_tags_tag_idx ON publication_tags (tag_id);
CREATE INDEX publication_tags_workspace_idx ON publication_tags (workspace_id);

CREATE TABLE idea_tags (
    item_id text NOT NULL,
    tag_id text NOT NULL,
    workspace_id text NOT NULL,
    PRIMARY KEY (item_id, tag_id),
    FOREIGN KEY (item_id, workspace_id) REFERENCES scratchpad_items(id, workspace_id) ON DELETE CASCADE,
    FOREIGN KEY (tag_id, workspace_id) REFERENCES content_tags(id, workspace_id) ON DELETE CASCADE
);
CREATE INDEX idea_tags_tag_idx ON idea_tags (tag_id);
CREATE INDEX idea_tags_workspace_idx ON idea_tags (workspace_id);
