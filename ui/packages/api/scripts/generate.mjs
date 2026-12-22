// Writes the client of kam's API, src/generated, which git does not keep. First Go writes the description,
// docs/openapi.json, from the route declarations (go generate ./..., then go run ./cmd/kam openapi); with --without-go
// the description already there is used, as in the image, where a Go stage wrote it. Then openapi-generator, the
// version pinned in openapitools.json, makes the client into a temporary folder, and only the files whose text changed
// are written, with LF line ends, so a run never rewrites files it didn't change. Needs Java.
import { spawnSync } from "node:child_process"
import { closeSync, mkdirSync, mkdtempSync, openSync, readdirSync, readFileSync, rmSync, statSync, writeFileSync } from "node:fs"
import { tmpdir } from "node:os"
import { dirname, join, relative } from "node:path"
import { fileURLToPath } from "node:url"

const root = join(dirname(fileURLToPath(import.meta.url)), "..")
const repo = join(root, "..", "..", "..")
const spec = join(repo, "docs", "openapi.json")
const client = join(root, "src", "generated")
const withoutGo = process.argv.includes("--without-go")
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

const fail = (message) => {
  console.error(message)
  rmSync(out, { recursive: true, force: true })
  process.exit(1)
}

// describe writes docs/openapi.json with Go. Go writes into a file, not into memory, and the description replaces the
// one there only when Go succeeded and it changed.
const describe = () => {
  const go = (args, stdout) => spawnSync("go", args, { cwd: repo, stdio: ["ignore", stdout, "inherit"] }).status === 0
  if (!go(["generate", "./..."], "inherit")) fail("Could not generate the Go code: run go generate ./... and fix what it says.")
  const file = openSync(join(out, "openapi.json"), "w")
  const ok = go(["run", "./cmd/kam", "openapi"], file)
  closeSync(file)
  if (!ok) fail("go run ./cmd/kam openapi failed.")
  const text = read(out, "openapi.json")
  if (text !== read(dirname(spec), "openapi.json")) writeFileSync(spec, text)
}

try {
  if (!withoutGo) describe()
  else if (!statSync(spec, { throwIfNoEntry: false })) fail("There is no docs/openapi.json: run this without --without-go.")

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
  if (run.status !== 0) fail(read(out, "generator.log") ?? "openapi-generator failed. It needs Java.")

  // Only the code is kept: the generator's own notes and markdown docs are not used.
  for (const extra of [".openapi-generator-ignore", ".openapi-generator", "docs"]) {
    rmSync(join(made, extra), { recursive: true, force: true })
  }
  const have = statSync(client, { throwIfNoEntry: false }) ? list(client) : []
  const changed = [...new Set([...list(made), ...have])].filter((file) => read(made, file) !== read(client, file))
  for (const file of changed) {
    const text = read(made, file)
    if (text === null) rmSync(join(client, file))
    else {
      mkdirSync(dirname(join(client, file)), { recursive: true })
      writeFileSync(join(client, file), text)
    }
  }
  console.log(changed.length ? `Wrote ${changed.length} files of the API client.` : "The API client was already up to date.")
} finally {
  rmSync(out, { recursive: true, force: true })
}
