import { useEffect, useState } from "react"
import { cn } from "@kam/ui"
import { secondsSince, type Piece } from "../../pilotAnswer"
import { PilotFold } from "../../PilotSteps"
import { noteClass, pulseClass } from "./classes"

// The summary can be steered by what Pilot read, so it stays plain text: no links, pictures or diagrams.
const plain = (thought: string) => thought.replace(/\*\*|^#+ /gm, "").trim()

/** Says that the model thinks and for how long, with the newest line of its summary. */
export function Thinking({ since, thought = "" }: { since: number; thought?: string }) {
    const [now, setNow] = useState(Date.now)
    useEffect(() => {
        const timer = setInterval(() => setNow(Date.now()), 1000)
        return () => clearInterval(timer)
    }, [])
    const newest = plain(thought).split("\n").at(-1)
    return (
        <div className="grid gap-1">
            <p className={cn(pulseClass, noteClass, "flex items-center gap-2")}>
                <span role="status">Thinking…</span>
                <span className="tabular-nums">{secondsSince(since, now)} s</span>
            </p>
            {newest && <p className={cn(noteClass, "wrap-anywhere")}>{newest}</p>}
        </div>
    )
}

/** What the model thought before it went on, folded. A saved answer does not know how long that took. */
export function Thoughts({ pieces }: { pieces: Piece[] }) {
    const seconds = pieces.reduce((sum, piece) => sum + (piece.seconds ?? 0), 0)
    const timed = pieces.every((piece) => piece.seconds !== undefined)
    return (
        <PilotFold title={timed ? `Thought for ${seconds} s` : "Thoughts"}>
            <p className={cn(noteClass, "wrap-anywhere whitespace-pre-wrap")}>
                {pieces.map((piece) => plain(piece.thought ?? "")).join("\n\n")}
            </p>
        </PilotFold>
    )
}
