// Writes the client of kam's API, src/generated, from docs/openapi.json with openapi-generator, the version pinned
// in openapitools.json. It generates into a temporary folder and then writes only the files whose text changed, with
// LF line ends, so a run never rewrites files it didn't change. src/generated/openapi.sha256 records the description
// it was made from: tests/apiClient.test.mjs and the Go suite compare it without Java.
// With --check it writes nothing and fails if the committed client differs from what the description gives.
// Generating needs Java; building kam does not, because the client is committed.
import { spawnSync } from "node:child_process"
import { createHash } from "node:crypto"
import { mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync, statSync, writeFileSync } from "node:fs"
import { tmpdir } from "node:os"
import { dirname, join, relative } from "node:path"
import { fileURLToPath } from "node:url"

const root = join(dirname(fileURLToPath(import.meta.url)), "..")
const spec = join(root, "..", "..", "..", "docs", "openapi.json")
const committed = join(root, "src", "generated")
const check = process.argv.includes("--check")
const out = mkdtempSync(join(tmpdir(), "kam-api-"))
const made = join(out, "client")
const log = join(out, "generator.log")

const properties = [
  "supportsES6=true",
  "typescriptThreePlus=true",
  "useSingleRequestParameter=true",
  "enumPropertyNaming=original",
  "modelPropertyNaming=original",
  "paramNaming=original",
].join(",")

const lf = (text) => text.replace(/\r\n/g, "\n")

const list = (base) => {
  const walk = (dir) =>
    readdirSync(dir).flatMap((name) => (statSync(join(dir, name)).isDirectory() ? walk(join(dir, name)) : [relative(base, join(dir, name))]))
  return walk(base).sort()
}

const read = (dir, file) => {
  try {
    return lf(readFileSync(join(dir, file), "utf8"))
  } catch {
    return null
  }
}

try {
  // The generator says a lot. It goes to a file, kept only to show when it fails: a child's output in memory filled
  // its buffer on Windows (ENOBUFS).
  const cli = join(root, "node_modules", ".bin", "openapi-generator-cli")
  const args = [
    // The pinned version: without the path, the CLI looks for openapitools.json where pnpm was started (ui/), does not
    // find it there and quietly uses its own default version, which writes every file differently.
    "--openapitools", join(root, "openapitools.json"),
    "generate", "-g", "typescript-fetch", "-i", spec, "-o", made, "--additional-properties", properties,
    // kam sends times as RFC 3339 text and the web app keeps them so; the generator would make Date objects.
    "--type-mappings", "DateTime=string,date=string",
    // Fields keep kam's names, also where they are words of TypeScript (new, private): they are fine as fields.
    "--reserved-words-mappings", "new=new,private=private",
    "--skip-validate-spec",
  ]
  const quoted = [cli, ...args].map((arg) => `"${arg}"`).join(" ")
  const run = spawnSync(`${quoted} > "${log}" 2>&1`, { cwd: root, shell: true, stdio: "ignore" })
  if (run.status !== 0) {
    process.stderr.write(read(out, "generator.log") ?? "openapi-generator failed.\n")
    rmSync(out, { recursive: true, force: true })
    process.exit(run.status ?? 1)
  }

  // Only the code is kept: the generator's own notes and markdown docs would be noise in the repository.
  for (const extra of [".openapi-generator-ignore", ".openapi-generator", "docs"]) {
    rmSync(join(made, extra), { recursive: true, force: true })
  }
  const hash = createHash("sha256").update(lf(readFileSync(spec, "utf8"))).digest("hex")
  writeFileSync(join(made, "openapi.sha256"), hash + "\n")

  const have = statSync(committed, { throwIfNoEntry: false }) ? list(committed) : []
  const changed = [...new Set([...list(made), ...have])].filter((file) => read(made, file) !== read(committed, file)).sort()

  if (check) {
    if (changed.length) {
      console.error("The committed API client differs from docs/openapi.json. Run: pnpm --filter @kam/api generate\n" + changed.join("\n"))
      process.exitCode = 1
    } else console.log("The API client matches docs/openapi.json.")
  } else {
    for (const file of changed) {
      const text = read(made, file)
      if (text === null) rmSync(join(committed, file))
      else {
        mkdirSync(dirname(join(committed, file)), { recursive: true })
        writeFileSync(join(committed, file), text)
      }
    }
    console.log(changed.length ? `Wrote ${changed.length} files:\n${changed.join("\n")}` : "The API client was already up to date.")
  }
} finally {
  rmSync(out, { recursive: true, force: true })
}
