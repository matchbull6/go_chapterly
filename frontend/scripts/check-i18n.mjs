import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";

const dir = process.argv[2] ?? join(import.meta.dirname, "../../i18n");
const source = "en.json";

function keys(value, prefix = "") {
  if (typeof value !== "object" || value === null) return [prefix];
  return Object.entries(value).flatMap(([key, child]) =>
    keys(child, prefix ? `${prefix}.${key}` : key),
  );
}

function load(file) {
  return new Set(keys(JSON.parse(readFileSync(join(dir, file), "utf8"))));
}

const expected = load(source);
let failed = false;

for (const file of readdirSync(dir).filter((f) => f.endsWith(".json"))) {
  if (file === source) continue;
  const actual = load(file);
  for (const key of expected.difference(actual)) {
    console.error(`${file}: missing ${key}`);
    failed = true;
  }
  for (const key of actual.difference(expected)) {
    console.error(`${file}: extra ${key} (not in ${source})`);
    failed = true;
  }
}

if (failed) process.exit(1);
console.log("i18n keys match");
