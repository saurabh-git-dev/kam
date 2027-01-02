// The styling rules keep colours, sizes, controls and dates in one place each: colours and sizes in tokens.css, the
// controls in the components package and every date in dates.ts. The files in tokens.baseline.json broke a rule when
// the check came; each count may only shrink, and a file leaves its list once it reaches zero. Lower a number when a
// file gets better, never raise it.
import test from "node:test"
import assert from "node:assert/strict"
import { readdirSync, readFileSync } from "node:fs"
import { join } from "node:path"
import { fileURLToPath } from "node:url"

const ui = fileURLToPath(new URL("..", import.meta.url))
const baseline = JSON.parse(readFileSync(new URL("tokens.baseline.json", import.meta.url), "utf8"))

const rules = {
    // A colour written as #rgb or #rrggbb, or a Tailwind value in brackets such as w-[20rem]. Variants such as
    // data-[side=top], not-[.sr-only] and transition-[color] only name a state or what animates.
    tokens: {
        pattern:
            /(?<![\w&])#(?:[0-9a-f]{8}|[0-9a-f]{6}|[0-9a-f]{3,4})\b|(?<!\b(?:data|aria|supports|nth|not|has|group-has|peer-has|in|transition))-\[[^\]\s]+\]/gi,
        skip: (file) => file.endsWith("/tokens.css"),
    },
    // The browser's own controls, which the components package wraps.
    controls: {
        pattern:
            /<select\b|type=["'{]+(?:checkbox|radio|range|date|time|datetime-local|month|week|color)\b/g,
        skip: (file) => file.startsWith("packages/components/") || !file.endsWith(".tsx"),
    },
    // A date written by hand. Numbers may still use toLocaleString(), without options.
    dates: {
        pattern: /toLocale(?:Date|Time)String\b|Intl\.DateTimeFormat\b|toLocaleString\(\s*[^)]*\{/g,
        skip: (file) => file === "src/shared/lib/dates.ts",
    },
}

function sources(folder) {
    return readdirSync(join(ui, folder), { recursive: true, withFileTypes: true })
        .filter(
            (one) => one.isFile() && /\.(tsx?|css)$/.test(one.name) && !/\.test\./.test(one.name),
        )
        .map((one) => join(one.parentPath, one.name).slice(ui.length).replaceAll("\\", "/"))
}

const files = [...sources("src"), ...sources("packages/components/src")].map((file) => [
    file,
    readFileSync(join(ui, file), "utf8"),
])

function counts({ pattern, skip }) {
    return new Map(
        files
            .filter(([file]) => !skip(file))
            .map(([file, text]) => [file, text.match(pattern)?.length ?? 0])
            .filter(([, count]) => count > 0),
    )
}

for (const [name, rule] of Object.entries(rules)) {
    const found = counts(rule)
    const listed = new Map(Object.entries(baseline[name]))

    test("No file breaks the " + name + " rule more than it did", () => {
        const over = [...found]
            .filter(([file, count]) => count > (listed.get(file) ?? 0))
            .map(([file, count]) => file + ": " + count + ", at most " + (listed.get(file) ?? 0))
        assert.deepEqual(over, [])
    })

    test("The " + name + " list only holds what is still there", () => {
        const stale = [...listed]
            .filter(([file, most]) => (found.get(file) ?? 0) < most)
            .map(([file, most]) => file + ": " + (found.get(file) ?? 0) + " now, listed as " + most)
        assert.deepEqual(stale, [])
    })
}
