// Writes the licences of every package that is part of the web app to the file named as the argument.
import { execSync } from "node:child_process"
import { existsSync, readdirSync, readFileSync, writeFileSync } from "node:fs"
import { join } from "node:path"

const found = JSON.parse(
    execSync("pnpm licenses list --prod --json", { encoding: "utf8", maxBuffer: 1 << 26 }),
)
const parts = []
for (const [license, packages] of Object.entries(found))
    for (const { name, versions, paths, homepage } of packages) {
        if (name === "elkjs") continue // Installed with Mermaid, but left out of the web app: see noElk.ts.
        const folder = paths.find((path) => path && existsSync(path))
        const files = folder
            ? readdirSync(folder).filter((file) => /^(licen[cs]e|copying|notice)/i.test(file))
            : []
        const text = files.map((file) => {
            try {
                return readFileSync(join(folder, file), "utf8").trim()
            } catch {
                return "" // A folder with that name.
            }
        })
        parts.push({
            name,
            text: `${name} ${versions.join(", ")}\nLicence: ${license}\n${homepage ?? ""}\n\n${text.join("\n\n")}`,
        })
    }
parts.sort((a, b) => a.name.localeCompare(b.name))
writeFileSync(
    process.argv[2],
    "kam contains the following software. Each part keeps its own licence.\n\n" +
        parts.map((part) => part.text.trim()).join("\n\n" + "=".repeat(80) + "\n\n") +
        "\n",
)
console.log(parts.length + " packages")
