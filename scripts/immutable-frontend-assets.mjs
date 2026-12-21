import { createHash } from "node:crypto";
import { constants } from "node:fs";
import { copyFile, cp, link, lstat, mkdir, readFile, readdir, rm } from "node:fs/promises";
import path from "node:path";
import { fileURLToPath } from "node:url";

const repositoryRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");

// PostMovo fork: the Image Editor's model files were the only immutable
// assets. With the editor removed the list is empty and these steps copy the
// frontend as it is.
export const immutableFrontendAssetDirectories = [];

const linkFallbackCodes = new Set(["EACCES", "EMLINK", "ENOSYS", "ENOTSUP", "EPERM", "EXDEV"]);
const validatedFileDigests = new Set();

async function pathExists(pathname) {
  try {
    await lstat(pathname);
    return true;
  } catch (error) {
    if (error?.code === "ENOENT") return false;
    throw error;
  }
}

async function expectedImmutableFrontendAssets() {
  return new Map();
}

async function sha256File(pathname) {
  const hash = createHash("sha256");
  hash.update(await readFile(pathname));
  return hash.digest("hex");
}

function shouldCopyFrontendPath(sourceDirectory, pathname) {
  const relative = path.relative(path.resolve(sourceDirectory), path.resolve(pathname));
  if (!relative || relative.startsWith(`..${path.sep}`) || relative === "..") return true;
  const [topLevelDirectory] = relative.split(path.sep);
  return !immutableFrontendAssetDirectories.includes(topLevelDirectory);
}

export async function copyFrontendWithoutImmutableAssets({ sourceDirectory, outputDirectory }) {
  await cp(sourceDirectory, outputDirectory, {
    recursive: true,
    force: true,
    preserveTimestamps: false,
    filter: (pathname) => shouldCopyFrontendPath(sourceDirectory, pathname),
  });
}

export async function validateImmutableFrontendAssets(sourceDirectory) {
  const sourceRoot = path.resolve(sourceDirectory);
  for (const directory of immutableFrontendAssetDirectories) {
    const source = path.join(sourceRoot, directory);
    if (!(await pathExists(source))) {
      throw new Error(`Missing canonical immutable frontend asset directory: ${source}`);
    }
  }
  for (const [relativePath, serializedContract] of await expectedImmutableFrontendAssets()) {
    const { size: expectedSize, sha256 } = JSON.parse(serializedContract);
    const pathname = path.join(sourceRoot, relativePath);
    let file;
    try {
      file = await lstat(pathname);
    } catch (error) {
      if (error?.code === "ENOENT") {
        throw new Error(`Missing canonical immutable frontend asset: ${pathname}`);
      }
      throw error;
    }
    if (!file.isFile() || (expectedSize !== null && file.size !== expectedSize)) {
      throw new Error(`Invalid canonical immutable frontend asset: ${pathname}`);
    }
    if (sha256 !== null) {
      const validationKey = [
        file.dev,
        file.ino,
        file.size,
        file.mtimeMs,
        file.ctimeMs,
        sha256,
      ].join(":");
      if (!validatedFileDigests.has(validationKey)) {
        if ((await sha256File(pathname)) !== sha256) {
          throw new Error(`Invalid canonical immutable frontend asset digest: ${pathname}`);
        }
        validatedFileDigests.add(validationKey);
      }
    }
  }
}

async function linkTree(source, destination) {
  await mkdir(destination, { recursive: true });
  for (const entry of await readdir(source, { withFileTypes: true })) {
    const sourcePath = path.join(source, entry.name);
    const destinationPath = path.join(destination, entry.name);
    if (entry.isDirectory()) {
      await linkTree(sourcePath, destinationPath);
      continue;
    }
    if (!entry.isFile()) {
      throw new Error(`Immutable frontend assets contain an unsupported entry: ${sourcePath}`);
    }
    try {
      await link(sourcePath, destinationPath);
    } catch (error) {
      if (!linkFallbackCodes.has(error?.code)) throw error;
      await copyFile(sourcePath, destinationPath, constants.COPYFILE_FICLONE);
    }
  }
}

export async function materializeImmutableFrontendAssets({ sourceDirectory, outputDirectory }) {
  const sourceRoot = path.resolve(sourceDirectory);
  const outputRoot = path.resolve(outputDirectory);
  if (sourceRoot === outputRoot) {
    throw new Error(`Immutable frontend asset source and output must differ: ${sourceRoot}`);
  }

  await validateImmutableFrontendAssets(sourceRoot);

  for (const directory of immutableFrontendAssetDirectories) {
    const source = path.join(sourceRoot, directory);
    const destination = path.join(outputRoot, directory);
    await rm(destination, { recursive: true, force: true });
    await linkTree(source, destination);
  }
}

export function frontendAssetOutputDirectories(surface, root = repositoryRoot) {
  if (surface === "web") {
    return [
      path.join(root, "apps/web/.svelte-kit/output/client"),
      path.join(root, "apps/web/build"),
    ];
  }
  if (surface === "marketing") return [path.join(root, "apps/marketing/dist")];
  throw new Error(`Unsupported immutable frontend asset surface: ${surface}`);
}

export async function materializeFrontendSurfaceAssets(surface, root = repositoryRoot) {
  const sourceDirectory = path.join(root, "apps/web/static");
  for (const outputDirectory of frontendAssetOutputDirectories(surface, root)) {
    await materializeImmutableFrontendAssets({ sourceDirectory, outputDirectory });
  }
}

if (import.meta.main) {
  const [surface, ...rest] = process.argv.slice(2);
  if (!surface || rest.length > 0) {
    throw new Error("Usage: bun scripts/immutable-frontend-assets.mjs <web|marketing>");
  }
  await materializeFrontendSurfaceAssets(surface);
}
