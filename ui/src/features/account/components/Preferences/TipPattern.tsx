import { IconButton, Input, Popover, PopoverContent, PopoverTrigger } from "@kam/ui"
import { CircleHelp } from "@kam/ui/icons"
import { useState } from "react"
import { patternText, patternTokens, tipLines } from "../../../../shared/lib/datePattern"
import type { PreferencesForm } from "./form"
import { Source } from "./Source"

const examples = ["YYYY-MM-DD HH:mm:ss Z", "ddd D MMM YYYY, h:mm a z", "DD.MM.YYYY HH:mm"]

/** What each token writes, and a few patterns to start from. */
function PatternHelp({ at }: { at: number }) {
    return (
        <Popover>
            <PopoverTrigger render={<IconButton label="How to write a pattern" />}>
                <CircleHelp />
            </PopoverTrigger>
            <PopoverContent align="end" className="w-96">
                <p>
                    Each token writes one part of the moment, in your time zone. Text in [brackets]
                    is written as it is.
                </p>
                <dl className="grid grid-cols-2 gap-x-4 gap-y-0.5 font-mono text-xs">
                    {patternTokens.map(([token, example]) => (
                        <div key={token} className="flex gap-4">
                            <dt className="w-9 text-ink">{token}</dt>
                            <dd className="text-ink-faint">{example}</dd>
                        </div>
                    ))}
                </dl>
                <p className="text-xs text-ink-faint">For example:</p>
                <ul className="grid gap-0.5 text-xs">
                    {examples.map((pattern) => (
                        <li key={pattern}>
                            <code>{pattern}</code>
                            <span className="text-ink-faint"> · {patternText(at, pattern)}</span>
                        </li>
                    ))}
                </ul>
            </PopoverContent>
        </Popover>
    )
}

/** The first line of a moment's tooltip: kam's full form, or the person's own pattern, with a live preview. */
export function TipPattern({ form, at }: { form: PreferencesForm; at: number }) {
    const saved = form.value.formats?.tip ?? ""
    // What is typed, until it is saved on leaving the field or with Enter.
    const [typed, setTyped] = useState<string | null>(null)
    const pattern = typed ?? saved
    const save = () => {
        const next = typed?.trim()
        // An empty value is left out of a change, so the person's own pattern is taken back instead.
        if (next === "" && saved && form.reset) form.reset("formats.tip")
        else if (next !== undefined && next !== saved) form.set({ formats: { tip: next } })
        setTyped(null)
    }
    return (
        <div className="grid gap-2 border-b px-4 py-3">
            <div className="flex flex-wrap items-center justify-between gap-x-5 gap-y-2">
                <label htmlFor="tip-pattern" className="min-w-0">
                    First line
                    <small className="mt-px block text-xs text-ink-faint">
                        Leave it empty for the full date and time with your time zone.
                    </small>
                </label>
                <div className="flex items-center gap-2">
                    <Source form={form} path="formats.tip" />
                    <Input
                        id="tip-pattern"
                        className="w-64 font-mono"
                        maxLength={60}
                        placeholder="YYYY-MM-DD HH:mm:ss Z"
                        value={pattern}
                        disabled={form.disabled}
                        onChange={(event) => setTyped(event.target.value)}
                        onBlur={save}
                        onKeyDown={(event) => event.key === "Enter" && save()}
                    />
                    <PatternHelp at={at} />
                </div>
            </div>
            <p className="text-xs text-ink-faint" aria-live="polite">
                Shows as <span className="text-ink">{tipLines(at, pattern.trim())[0]}</span>
            </p>
        </div>
    )
}
