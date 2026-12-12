import fs from "node:fs";
import path from "node:path";

// parse target version from cli args or semver bump keyword
const args = process.argv.slice(2);
const input = args[0]?.trim();

if (!input) {
  console.error("Usage: bun run bump-version <new-version | patch | minor>");
  process.exit(1);
}

const rootDir = process.cwd();

// read and parse a json file relative to project root
function readJson(relPath: string) {
  const fullPath = path.join(rootDir, relPath);
  return JSON.parse(fs.readFileSync(fullPath, "utf-8"));
}

// write formatted json relative to project root
function writeJson(relPath: string, data: unknown) {
  const fullPath = path.join(rootDir, relPath);
  fs.writeFileSync(fullPath, JSON.stringify(data, null, 2) + "\n", "utf-8");
}

const rootPkg = readJson("package.json");
const currentVersion = rootPkg.version || "0.1.0";

// compute next 0.x.y version for beta release cadence
function computeNextVersion(current: string, bumpType: string): string {
  const parts = current.split(".").map((n) => Number.parseInt(n, 10));
  if (parts.length !== 3 || parts.some(Number.isNaN)) {
    throw new Error(`Invalid semver version: ${current}`);
  }

  const [major, minor, patch] = parts;
  if (bumpType === "patch") {
    return `${major}.${minor}.${patch + 1}`;
  }
  if (bumpType === "minor") {
    return `${major}.${minor + 1}.0`;
  }
  if (/^\d+\.\d+\.\d+$/.test(bumpType)) {
    return bumpType;
  }
  throw new Error(`Unrecognized version or bump type (expected patch, minor, or x.y.z): ${bumpType}`);
}

const targetVersion = computeNextVersion(currentVersion, input);
console.log(`Bumping version from ${currentVersion} -> ${targetVersion}...\n`);

const touchedFiles: string[] = [];

// 1. package.json
rootPkg.version = targetVersion;
writeJson("package.json", rootPkg);
touchedFiles.push("package.json");

// 2. mygo.config.ts
const mygoConfigPath = path.join(rootDir, "mygo.config.ts");
let mygoConfigContent = fs.readFileSync(mygoConfigPath, "utf-8");
mygoConfigContent = mygoConfigContent.replace(/version:\s*".*?",/, `version: "${targetVersion}",`);
fs.writeFileSync(mygoConfigPath, mygoConfigContent, "utf-8");
touchedFiles.push("mygo.config.ts");

// 3. src/vite/version.ts
const versionTsPath = path.join(rootDir, "src/vite/version.ts");
let versionTsContent = fs.readFileSync(versionTsPath, "utf-8");
versionTsContent = versionTsContent.replace(
  /export const APP_VERSION = ".*?";/,
  `export const APP_VERSION = "${targetVersion}";`,
);
fs.writeFileSync(versionTsPath, versionTsContent, "utf-8");
touchedFiles.push("src/vite/version.ts");

// 4. CHANGELOG.md
const changelogPath = path.join(rootDir, "CHANGELOG.md");
if (fs.existsSync(changelogPath)) {
  let changelogContent = fs.readFileSync(changelogPath, "utf-8");
  if (!changelogContent.includes(`## [${targetVersion}]`)) {
    const today = new Date().toISOString().slice(0, 10);
    const newSection = `## [${targetVersion}] - ${today}\n\n### Changed\n\n- Version bump to ${targetVersion}.\n\n`;
    changelogContent = changelogContent.replace(/(## \[\d+\.\d+\.\d+\])/, `${newSection}$1`);
    fs.writeFileSync(changelogPath, changelogContent, "utf-8");
    touchedFiles.push("CHANGELOG.md");
  }
}

console.log(`Successfully updated ${touchedFiles.length} files:`);
for (const file of touchedFiles) {
  console.log(`  - ${file}`);
}
console.log(`\nVersion successfully bumped to ${targetVersion}.`);
