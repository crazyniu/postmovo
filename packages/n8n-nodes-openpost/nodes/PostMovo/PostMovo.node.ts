import { VersionedNodeType } from "n8n-workflow";

import { PostMovoV1 } from "./v1/PostMovoV1.node";

export class PostMovo extends VersionedNodeType {
  constructor() {
    const baseDescription = {
      displayName: "PostMovo",
      name: "postMovo",
      icon: { light: "file:postmovo.svg", dark: "file:postmovo.dark.svg" } as const,
      group: ["output" as const],
      description: "Publish, schedule, and inspect PostMovo posts.",
      defaultVersion: 1,
    };
    super(
      {
        1: new PostMovoV1(),
      },
      baseDescription,
    );
  }
}
