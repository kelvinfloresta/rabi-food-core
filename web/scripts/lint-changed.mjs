// Lints only the lines changed since a base ref, so existing code is fixed when someone works on it instead
// of in one large cleanup. Shared by CI and the Claude Code edit hook, so both enforce the same lines.
//
//   node scripts/lint-changed.mjs <base-ref> [--fix-imports] [file ...]
//
// Without files, every .ts/.tsx file changed since the merge base is checked. Exit codes: 0 clean,
// 1 violations, 2 the check itself failed.
import { execFileSync } from "node:child_process";
import { existsSync } from "node:fs";
import { relative } from "node:path";

const LINTED_FILE = /\.(ts|tsx)$/;
const ERROR_SEVERITY = 2;
// The oldest Node ESLint 10 supports that is still maintained (its engines also allow 20.19, which is end of life).
const MIN_NODE_MAJOR = 22;
const MIN_NODE_MINOR = 13;
const SORT_RULES = new Set(["simple-import-sort/imports", "simple-import-sort/exports"]);

function git(...args) {
  return execFileSync("git", args, { encoding: "utf8", stdio: ["ignore", "pipe", "pipe"] });
}

function splitNul(output) {
  return output.split("\0").filter(Boolean);
}

// Renamed files mapped to their path at the base, so a moved file only reports the lines that changed in it.
function renames(base) {
  const fields = splitNul(git("diff", "--name-status", "-M", "-z", "--relative", base));
  const previous = new Map();
  for (let i = 0; i < fields.length; i++) {
    if (fields[i].startsWith("R")) {
      previous.set(fields[i + 2], fields[i + 1]);
      i += 2;
    } else {
      i += 1;
    }
  }
  return previous;
}

function isTracked(file) {
  try {
    git("ls-files", "--error-unmatch", file);
    return true;
  } catch {
    return false;
  }
}

// Lines present in the working tree but not at the base; null means the whole file is new.
function changedLines(base, file, previousPath) {
  if (!isTracked(file)) return null;

  const paths = previousPath ? [previousPath, file] : [file];
  const lines = new Set();
  for (const hunk of git("diff", "-U0", "-M", "--relative", base, "--", ...paths).matchAll(/^@@ -\S+ \+(\d+)(?:,(\d+))? @@/gm)) {
    const start = Number(hunk[1]);
    const count = hunk[2] === undefined ? 1 : Number(hunk[2]);
    for (let line = start; line < start + count; line++) lines.add(line);
  }
  return lines;
}

async function main() {
  // A Node too old for ESLint fails while loading it, with an exit code that would read as violations. The
  // minimum is ESLint's, not web/.nvmrc: a local Node 22 lints the same as CI's Node 24.
  const [major, minor] = process.versions.node.split(".").map(Number);
  if (major < MIN_NODE_MAJOR || (major === MIN_NODE_MAJOR && minor < MIN_NODE_MINOR)) {
    throw new Error(`ESLint needs Node ${MIN_NODE_MAJOR}.${MIN_NODE_MINOR} or newer, running ${process.versions.node}`);
  }
  const { ESLint } = await import("eslint");

  const args = process.argv.slice(2);
  const fixImports = args.includes("--fix-imports");
  const [ref, ...requested] = args.filter((arg) => arg !== "--fix-imports");
  if (!ref) throw new Error("usage: lint-changed.mjs <base-ref> [--fix-imports] [file ...]");

  // Against the merge base, so lines changed on the base branch since this branch started are not ours.
  const base = git("merge-base", ref, "HEAD").trim();
  const candidates = requested.length > 0
    ? requested
    : [
      ...splitNul(git("diff", "--name-only", "-z", "--relative", "--diff-filter=ACMR", base)),
      ...splitNul(git("ls-files", "--others", "--exclude-standard", "-z")),
    ];
  const files = candidates.filter((file) => LINTED_FILE.test(file) && existsSync(file));
  if (files.length === 0) return 0;

  // Import and export order have a safe automatic fix, so it is applied to the whole file; every other
  // rule only reports.
  const eslint = new ESLint({ fix: fixImports && ((message) => SORT_RULES.has(message.ruleId)) });
  const results = await eslint.lintFiles(files);
  if (fixImports) await ESLint.outputFixes(results);

  const previous = renames(base);
  let violations = 0;
  for (const result of results) {
    const file = relative(process.cwd(), result.filePath);
    const lines = changedLines(base, file, previous.get(file));
    for (const message of result.messages) {
      if (message.severity !== ERROR_SEVERITY) continue;
      if (lines !== null && !message.fatal && !lines.has(message.line)) continue;
      violations++;
      // One line per violation: some messages quote multi-line JSX, and the hook reads line by line.
      const text = message.message.replace(/\s+/g, " ");
      console.log(`${file}:${message.line}:${message.column} ${text} (${message.ruleId ?? "parse"})`);
    }
  }
  return violations > 0 ? 1 : 0;
}

main().then(
  (code) => process.exit(code),
  (error) => {
    console.error(error.message);
    process.exit(2);
  },
);
