import { useEffect, useState } from "react"
import { cn } from "@kam/ui"
import type { Piece } from "../../pilotAnswer"
import { PilotFold } from "../../PilotSteps"
import { noteClass, pulseClass } from "./classes"

// The summary can be steered by what Pilot read, so it stays plain text: no links, pictures or diagrams.
export const plain = (thought: string) => thought.replace(/\*\*|^#+ /gm, "").trim()
const newestLine = (thought = "") => plain(thought).split("\n").at(-1)

export const timeOf = (pieces: Piece[]) => pieces.reduce((sum, piece) => sum + (piece.took ?? 0), 0)

/** Says that the model thinks and for how long, with the newest line of its summary. */
export function Thinking({ since, thought }: { since: number; thought?: string }) {
    const [now, setNow] = useState(Date.now)
    useEffect(() => {
        const timer = setInterval(() => setNow(Date.now()), 1000)
        return () => clearInterval(timer)
    }, [])
    const newest = newestLine(thought)
    return (
        <div className="grid gap-1">
            <p className={cn(pulseClass, noteClass, "flex items-center gap-2")}>
                <span role="status">Thinking…</span>
                <span className="tabular-nums">
                    {Math.max(0, Math.floor((now - since) / 1000))} s
                </span>
            </p>
            {newest && <p className={cn(noteClass, "wrap-anywhere")}>{newest}</p>}
        </div>
    )
}

/** What the model thought before it went on, folded. A saved answer does not know how long that took. */
export function Thoughts({ pieces }: { pieces: Piece[] }) {
    const timed = pieces.every((piece) => piece.took !== undefined)
    const seconds = Math.max(1, Math.round(timeOf(pieces) / 1000))
    return (
        <PilotFold
            title={timed ? `Thought for ${seconds} s` : "Thoughts"}
            // Short thinking is over before its summary can be read, so its newest line stays.
            preview={newestLine(pieces.at(-1)?.thought)}
        >
            <p className={cn(noteClass, "wrap-anywhere whitespace-pre-wrap")}>
                {pieces.map((piece) => plain(piece.thought ?? "")).join("\n\n")}
            </p>
        </PilotFold>
    )
}
