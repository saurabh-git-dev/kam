import { Button } from "@kam/ui"
import { useMemo, useState } from "react"
import { merge, type Part } from "./textDiff"

type Choice = "mine" | "theirs" | "both"

const choiceLabels = [
    ["theirs", "Keep theirs"],
    ["mine", "Keep mine"],
    ["both", "Keep both"],
] as const

function textOf(part: Part, choice: Choice) {
    if (choice === "mine") return part.mine
    if (choice === "theirs") return part.theirs
    return [...part.theirs, ...part.mine]
}

/** The text a part ends with: the choice where both changed it, else the one change in it. */
function chosenText(part: Part, choice: Choice) {
    if (part.by === "both") return textOf(part, choice)
    return textOf(part, part.by === "them" ? "theirs" : "mine")
}

/** One side of a part: whose it is and its lines. */
function Side({ title, lines, chosen }: { title: string; lines: string[]; chosen: boolean }) {
    return (
        <div
            className={
                "min-w-0 rounded-md border p-3 " + (chosen ? "border-primary" : "border-line")
            }
        >
            <p className="mb-1 text-xs font-semibold text-muted">{title}</p>
            <p className="text-sm wrap-anywhere whitespace-pre-wrap">
                {lines.join("\n").trim() || <em className="text-muted">Removed</em>}
            </p>
        </div>
    )
}

/** A part of the text: unchanged, changed by one of them, or changed by both with a choice to make. */
function PartRow({
    part,
    name,
    choice,
    choose,
}: {
    part: Part
    name: string
    choice?: Choice
    choose: (choice: Choice) => void
}) {
    if (part.by === "nobody")
        return (
            <p className="truncate border-l-2 border-line pl-3 text-xs text-muted">
                {part.mine.find((line) => line.trim())?.slice(0, 120) ?? "…"}
                {part.mine.length > 1 && " … " + part.mine.length + " lines without a conflict"}
            </p>
        )
    if (part.by !== "both")
        return (
            <Side
                title={part.by === "me" ? "Your change" : name + "’s change"}
                lines={textOf(part, part.by === "me" ? "mine" : "theirs")}
                chosen
            />
        )
    return (
        <fieldset className="grid gap-2 rounded-md bg-sidebar p-3">
            <legend className="sr-only">Both changed this part</legend>
            <div className="grid gap-2 md:grid-cols-2">
                <Side
                    title={name}
                    lines={part.theirs}
                    chosen={choice === "theirs" || choice === "both"}
                />
                <Side
                    title="You"
                    lines={part.mine}
                    chosen={choice === "mine" || choice === "both"}
                />
            </div>
            <div className="flex flex-wrap gap-2">
                {choiceLabels.map(([one, label]) => (
                    <Button
                        key={one}
                        type="button"
                        size="sm"
                        variant={choice === one ? "default" : "outline"}
                        aria-pressed={choice === one}
                        onClick={() => choose(one)}
                    >
                        {label}
                    </Button>
                ))}
            </div>
        </fieldset>
    )
}

/**
 * Two people changed the same page. What only one of them changed is taken over; where both changed the same part,
 * the person chooses.
 */
export function MergeTexts({
    base,
    mine,
    theirs,
    name,
    busy,
    done,
    cancel,
}: {
    /** The text both started from. Without it every difference is a choice. */
    base?: string
    mine: string
    theirs: string
    /** Who published the other text. */
    name: string
    busy?: boolean
    done: (text: string) => void
    cancel: () => void
}) {
    const parts = useMemo(
        () =>
            base === undefined
                ? merge(theirs, mine, theirs).map((part) =>
                      part.by === "me" ? { ...part, by: "both" as const } : part,
                  )
                : merge(base, mine, theirs),
        [base, mine, theirs],
    )
    const [choices, setChoices] = useState<Record<number, Choice>>({})
    const open = parts.filter((part, i) => part.by === "both" && !choices[i]).length
    const taken = parts.filter((part) => part.by === "me" || part.by === "them").length
    return (
        <section
            aria-label="Put both texts together"
            className="mb-6 rounded-lg border border-line p-4"
        >
            <h3 className="font-semibold">{name} published this page while you were writing</h3>
            <p className="mt-1 text-sm text-muted">
                {taken > 0 &&
                    (taken === 1 ? "One change is " : taken + " changes are ") +
                        "taken over without a question. "}
                {parts.some((part) => part.by === "both")
                    ? "Choose what to keep where you both changed the same part."
                    : "You changed different parts, so there is nothing to choose."}
            </p>
            <div className="my-4 grid max-h-[60vh] gap-3 overflow-auto">
                {parts.map((part, i) => (
                    <PartRow
                        key={i}
                        part={part}
                        name={name}
                        choice={choices[i]}
                        choose={(choice) => setChoices((old) => ({ ...old, [i]: choice }))}
                    />
                ))}
            </div>
            <div className="flex flex-wrap items-center gap-2">
                <Button
                    type="button"
                    size="sm"
                    disabled={open > 0 || busy}
                    onClick={() =>
                        done(parts.flatMap((part, i) => chosenText(part, choices[i])).join("\n"))
                    }
                >
                    Use this text
                </Button>
                <Button type="button" variant="outline" size="sm" onClick={cancel}>
                    Not now
                </Button>
                {open > 0 && (
                    <small className="text-muted">
                        {open === 1 ? "One choice left" : open + " choices left"}
                    </small>
                )}
            </div>
        </section>
    )
}
