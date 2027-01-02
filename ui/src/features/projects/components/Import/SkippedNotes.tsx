import { plural, type Run } from "./types"

export function SkippedNotes({ skipped }: { skipped: Run["skipped"] }) {
    if (!skipped.length) return null
    return (
        <details>
            <summary className="cursor-pointer text-sm">
                {plural(skipped.length, "note")} on what was left out
            </summary>
            <ul className="mt-2 grid gap-1 text-sm">
                {skipped.map((one, index) => (
                    <li key={index}>
                        <span className="font-medium">{one.key}</span>{" "}
                        <span className="text-ink-faint">{one.reason}</span>
                    </li>
                ))}
            </ul>
        </details>
    )
}
