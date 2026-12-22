# Changes fragments

Create per-ticket changelog entries here as `changes/<name>.md`
(descriptive names are fine; parallel tickets never conflict).

Each file should group items under `### Added`, `### Changed`, `### Fixed`, etc.:

```
### Fixed

- Describe the user-visible fix.
```

Write one for every change a user can notice. `bun run check -- changelog`
checks their form. PostMovo deploys on merge and has no versions, so nothing
collects the fragments yet.
