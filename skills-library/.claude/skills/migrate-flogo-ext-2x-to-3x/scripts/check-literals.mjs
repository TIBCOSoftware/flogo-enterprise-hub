#!/usr/bin/env node
// Compares string, template and regex literals between a V2 handler and its migrated V3 module.
// Usage: node check-literals.mjs <v2-file> <v3-file>
// Counts occurrences, so removing one of two identical literals is reported.
// Works for TypeScript and Go. Comments and module specifiers (TS import/export-from, Go import lines and
// blocks) are ignored. Exit code 1 on any difference.
// Known limits: this is a lightweight scanner, not a full tokenizer. It does not track nested template
// literals (a template inside a `${...}` of another template) or a regex literal that follows the closing
// parenthesis of a control-flow header such as `if (x) /re/.test(y)`. Review those by eye in the diff.
import { readFileSync } from "node:fs";

// Characters after which a "/" starts a regex literal rather than a division.
const REGEX_PREFIX = new Set(["(", ",", "=", ":", "[", "!", "&", "|", "?", "{", "}", ";", "+", "-", "*", "%", "<", ">", "~", "^"]);
const REGEX_KEYWORDS = ["return", "typeof", "case", "do", "else", "in", "of", "void"];

function scan(src) {
  const out = [];
  let i = 0;
  let lastSignificant = "";
  let lastWord = "";
  let prevWord = "";
  let importBlock = false; // inside Go `import ( ... )` or TS `import(...)`
  while (i < src.length) {
    const c = src[i];
    const n = src[i + 1];
    if (c === "/" && n === "/") {
      while (i < src.length && src[i] !== "\n") i++;
      continue;
    }
    if (c === "/" && n === "*") {
      const end = src.indexOf("*/", i + 2);
      i = end === -1 ? src.length : end + 2;
      continue;
    }
    if (c === "'" || c === '"' || c === "`") {
      let j = i + 1;
      while (j < src.length && src[j] !== c) {
        if (src[j] === "\\") j++;
        else if (c !== "`" && src[j] === "\n") break;
        j++;
      }
      const isSpecifier = importBlock || lastWord === "import" || lastWord === "from" || prevWord === "import";
      if (!isSpecifier) out.push(src.slice(i, j + 1));
      i = j + 1;
      lastSignificant = c;
      lastWord = "";
      prevWord = "";
      continue;
    }
    if (c === "/" && (lastSignificant === "" || REGEX_PREFIX.has(lastSignificant) || REGEX_KEYWORDS.includes(lastWord))) {
      let j = i + 1;
      let inClass = false;
      while (j < src.length && src[j] !== "\n") {
        if (src[j] === "\\") { j += 2; continue; }
        if (src[j] === "[") inClass = true;
        else if (src[j] === "]") inClass = false;
        else if (src[j] === "/" && !inClass) break;
        j++;
      }
      j++;
      while (j < src.length && /[a-z]/i.test(src[j])) j++;
      out.push(src.slice(i, j));
      i = j;
      lastSignificant = "/";
      lastWord = "";
      continue;
    }
    if (/\s/.test(c)) { i++; continue; }
    if (/[A-Za-z0-9_$]/.test(c)) {
      let j = i;
      while (j < src.length && /[A-Za-z0-9_$]/.test(src[j])) j++;
      prevWord = lastWord;
      lastWord = src.slice(i, j);
      lastSignificant = "w";
      i = j;
      continue;
    }
    if (c === "(" && lastWord === "import") importBlock = true;
    else if (c === ")" && importBlock) importBlock = false;
    lastSignificant = c;
    lastWord = "";
    prevWord = "";
    i++;
  }
  return out;
}

function literals(path) {
  const src = readFileSync(path, "utf8");
  const counts = new Map();
  for (const lit of scan(src)) counts.set(lit, (counts.get(lit) ?? 0) + 1);
  return counts;
}

const [v2Path, v3Path] = process.argv.slice(2);
if (!v2Path || !v3Path) {
  console.error("usage: node check-literals.mjs <v2-file> <v3-file>");
  process.exit(2);
}

const v2 = literals(v2Path);
const v3 = literals(v3Path);
let removed = 0;
let added = 0;
for (const lit of [...new Set([...v2.keys(), ...v3.keys()])].sort()) {
  const d = (v3.get(lit) ?? 0) - (v2.get(lit) ?? 0);
  if (d < 0) { console.log(`- ${lit}${d < -1 ? `  (x${-d})` : ""}`); removed -= d; }
  if (d > 0) { console.log(`+ ${lit}${d > 1 ? `  (x${d})` : ""}`); added += d; }
}
console.log(`${v3Path}: ${removed} removed, ${added} added`);
process.exit(removed || added ? 1 : 0);
