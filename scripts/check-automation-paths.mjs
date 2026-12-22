#!/usr/bin/env bun

import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";
import path from "node:path";
import { load } from "js-yaml";

// Validate maintained inputs, never generated artifacts or runner-local paths.
export function validateAutomationPaths(root, files) {
  const problems = [];
  const readYAML = (file) => load(readFileSync(path.join(root, file), "utf8"));
  const workflows = files.filter((file) => /^\.github\/workflows\/[^/]+\.ya?ml$/.test(file));

  function matches(pattern, value) {
    return new Bun.Glob(pattern).match(value);
  }

  function requireInput(value, label, { directory = false } = {}) {
    if (!value || value.includes("${{")) return;
    for (const input of value
      .split("\n")
      .map((line) => line.trim())
      .filter(Boolean)) {
      const target = path.posix.normalize(input);
      const found = directory
        ? target === "." || files.some((file) => file.startsWith(`${target}/`))
        : files.some((file) => matches(target, file));
      if (!found)
        problems.push(`${label}: no tracked ${directory ? "directory" : "input"} matches ${input}`);
    }
  }

  for (const file of workflows) {
    const workflow = readYAML(file);
    requireInput(workflow.defaults?.run?.["working-directory"], `${file} defaults`, {
      directory: true,
    });
    for (const [id, job] of Object.entries(workflow.jobs ?? {})) {
      const label = `${file} job ${id}`;
      if (job.uses?.startsWith("./")) requireInput(job.uses, `${label} local workflow`);
      const defaultDirectory =
        job.defaults?.run?.["working-directory"] ?? workflow.defaults?.run?.["working-directory"];
      requireInput(defaultDirectory, `${label} defaults`, { directory: true });
      for (const step of job.steps ?? []) {
        requireInput(step["working-directory"], label, { directory: true });
        if (step.uses?.startsWith("./")) {
          const directory = path.posix.normalize(step.uses);
          if (
            !["action.yml", "action.yaml", "Dockerfile"].some((entrypoint) =>
              files.includes(path.posix.join(directory, entrypoint)),
            )
          ) {
            problems.push(`${label} local action: no tracked entrypoint in ${step.uses}`);
          }
        }
        for (const key of [
          "go-version-file",
          "node-version-file",
          "bun-version-file",
          "cache-dependency-path",
        ]) {
          requireInput(step.with?.[key], `${label} ${key}`);
        }
      }
    }
  }

  return { problems, workflows: workflows.length };
}

if (import.meta.main) {
  const root = process.cwd();
  const files = execFileSync("git", ["ls-files", "-z"], {
    cwd: root,
    encoding: "utf8",
  })
    .split("\0")
    .filter(Boolean);
  const result = validateAutomationPaths(root, files);
  if (result.problems.length) {
    console.error(result.problems.join("\n"));
    process.exitCode = 1;
  } else {
    console.log(`Automation paths valid: ${result.workflows} workflow(s).`);
  }
}
