import { Button, IconButton, Popover, PopoverContent, PopoverTrigger, Textarea } from "@kam/ui"
import { CircleHelp, Plus } from "@kam/ui/icons"
import { useState } from "react"
import {
    defaultTip,
    patternText,
    patternTokens,
    tipAdditions,
    tipLines,
    unknownZones,
} from "../../../../shared/lib/datePattern"
import type { PreferencesForm } from "./form"
import { Source } from "./Source"

const examples = ["YYYY-MM-DD HH:mm:ss Z", "ddd D MMM, HH:mm\n{UTC} HH:mm [UTC]"]

/** What each token writes, how a line takes another zone, and a few patterns, all for the same moment. */
function PatternHelp({ at }: { at: number }) {
    return (
        <Popover>
            <PopoverTrigger render={<IconButton label="How to write a pattern" />}>
                <CircleHelp />
            </PopoverTrigger>
            <PopoverContent align="end" className="w-96">
                <p>
                    Each line is one line of the tooltip. Each token writes one part of the moment,
                    and text in [brackets] is written as it is.
                </p>
                <dl className="grid grid-cols-2 gap-x-4 gap-y-0.5 font-mono text-xs">
                    {patternTokens.map(([token]) => (
                        <div key={token} className="flex gap-4">
                            <dt className="w-9 text-ink">{token}</dt>
                            <dd className="truncate text-ink-faint">{patternText(at, token)}</dd>
                        </div>
                    ))}
                </dl>
                <p>
                    A line is in your time zone. To write it in another, start it with the zone in
                    braces, such as <code>{"{UTC}"}</code> or <code>{"{Europe/London}"}</code>.
                </p>
                <p className="text-xs text-ink-faint">For example:</p>
                <ul className="grid gap-2 text-xs">
                    {examples.map((pattern) => (
                        <li key={pattern} className="grid gap-0.5">
                            <code className="whitespace-pre">{pattern}</code>
                            {tipLines(at, pattern).map((line) => (
                                <span key={line} className="text-ink-faint">
                                    {line}
                                </span>
                            ))}
                        </li>
                    ))}
                </ul>
            </PopoverContent>
        </Popover>
    )
}

/** Each line the same, without the spaces at its end, and without empty lines at either end. */
const tidy = (pattern: string) =>
    pattern
        .split("\n")
        .map((line) => line.trimEnd())
        .join("\n")
        .trim()

/** The tooltip on a moment: a pattern of one line per tooltip line, with a live preview of every line. */
export function TipPattern({ form, at }: { form: PreferencesForm; at: number }) {
    const saved = form.value.formats?.tip ?? ""
    // What is typed, until it is saved on leaving the field.
    const [typed, setTyped] = useState<string | null>(null)
    const pattern = typed ?? (saved || defaultTip)
    const unknown = unknownZones(pattern)
    const save = (next: string) => {
        const tip = tidy(next) === defaultTip ? "" : tidy(next)
        setTyped(null)
        if (tip === saved) return
        // An empty value is left out of a change, so going back to kam's own takes the person's pattern back.
        if (!tip && form.reset) form.reset("formats.tip")
        else form.set({ formats: { tip } })
    }
    return (
        <div className="grid gap-3 px-4 py-3">
            <div className="flex flex-wrap items-start justify-between gap-x-5 gap-y-2">
                <label htmlFor="tip-pattern" className="min-w-0">
                    Pattern
                    <small className="mt-px block text-xs text-ink-faint">
                        One line of the tooltip per line. Empty lines are skipped.
                    </small>
                </label>
                <div className="flex items-center gap-2">
                    <Source form={form} path="formats.tip" />
                    <PatternHelp at={at} />
                </div>
            </div>
            <Textarea
                id="tip-pattern"
                className="font-mono"
                rows={3}
                maxLength={600}
                spellCheck={false}
                value={pattern}
                disabled={form.disabled}
                aria-invalid={unknown.length > 0}
                aria-describedby="tip-preview"
                onChange={(event) => setTyped(event.target.value)}
                onBlur={() => typed !== null && save(typed)}
            />
            {unknown.length > 0 && (
                <p className="text-xs text-bad" role="alert">
                    {unknown.length === 1
                        ? "This time zone isn't known: "
                        : "These time zones aren't known: "}
                    {unknown.join(", ")}. Its lines are written in your own time zone.
                </p>
            )}
            <div className="flex flex-wrap gap-2">
                {tipAdditions.map(([name, line]) => (
                    <Button
                        key={name}
                        variant="outline"
                        size="sm"
                        disabled={form.disabled}
                        onClick={() => save(tidy(pattern) + "\n" + line)}
                    >
                        <Plus />
                        {name}
                    </Button>
                ))}
            </div>
            <div id="tip-preview" className="grid gap-1 text-xs text-ink-faint" aria-live="polite">
                Shows as
                <div className="grid w-fit gap-0.5 rounded-md bg-sub px-2.5 py-1.5 text-ink">
                    {tipLines(at, pattern).map((line, i) => (
                        <span key={i}>{line}</span>
                    ))}
                </div>
            </div>
        </div>
    )
}
