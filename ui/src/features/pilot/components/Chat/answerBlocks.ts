import type { Piece } from "../../pilotAnswer"

export type Step = NonNullable<Piece["step"]>

/** The parts of an answer as the page lays them out, in order. */
export type Block =
    | { kind: "thoughts"; key: string; pieces: Piece[] }
    | { kind: "steps"; key: string; steps: Step[] }
    /** Every lookup and thought of a finished answer, behind one line above its text. */
    | { kind: "lookups"; key: string; steps: Step[]; thoughts: Piece[] }
    | { kind: "subs"; key: string; ids: string[]; collectors: boolean }
    | { kind: "advice"; key: string; step: Step }
    | { kind: "plan"; key: string }
    | { kind: "text"; key: string; text: string }

/** A lookup is a step that is nothing more: no card of its own and no choice. */
const lookup = (step: Step) =>
    !step.suggests && !step.choices && !step.sub && !step.subs?.length && !step.advice

/** A finished answer with this many lookups shows them behind one line. */
const foldFrom = 4

export function blocksOf(parts: Piece[], finished: boolean): Block[] {
    const blocks: Block[] = []
    // Every action of the answer is in one plan, shown where the first of them was made.
    const plan = parts.find((part) => part.step?.suggests)?.step?.id
    const lookups = parts.flatMap((part) => (part.step && lookup(part.step) ? [part.step] : []))
    const fold = finished && lookups.length >= foldFrom
    if (fold)
        blocks.push({
            kind: "lookups",
            key: "lookups",
            steps: lookups,
            thoughts: parts.filter((part) => part.thought),
        })
    // It often thinks between lookups. One fold for all of that keeps the answer readable.
    let thoughts: Piece[] = []
    let steps: Step[] = []
    const flush = (key: string) => {
        if (thoughts.length) blocks.push({ kind: "thoughts", key: key + "t", pieces: thoughts })
        if (steps.length) blocks.push({ kind: "steps", key: key + "s", steps })
        thoughts = []
        steps = []
    }
    parts.forEach((part, i) => {
        const { step, text, thought } = part
        if (thought) {
            if (!fold) thoughts.push(part)
        } else if (step?.choices) {
            return
        } else if (step && lookup(step)) {
            if (!fold) steps.push(step)
        } else if (step) {
            flush(String(i))
            const last = blocks.at(-1)
            if (step.sub && last?.kind === "subs" && !last.collectors) last.ids.push(step.sub)
            else if (step.sub)
                blocks.push({ kind: "subs", key: step.id, ids: [step.sub], collectors: false })
            else if (step.subs?.length)
                blocks.push({ kind: "subs", key: step.id, ids: step.subs, collectors: true })
            else if (step.advice) blocks.push({ kind: "advice", key: step.id, step })
            else if (step.id === plan) blocks.push({ kind: "plan", key: step.id })
        } else if (text) {
            flush(String(i))
            blocks.push({ kind: "text", key: String(i), text })
        }
    })
    flush("end")
    return blocks
}

const times = (n: number) => (n === 1 ? "once" : n + " times")

/** What a fold of lookups holds, such as "Read 6 things, searched 2 times · 1 found nothing". */
export function stepsTitle(steps: Step[]) {
    const read = steps.filter((step) => /^Read\b/.test(step.text)).length
    const searched = steps.filter((step) => /^(Searched|Looked (for|through))\b/.test(step.text))
    const other = steps.length - read - searched.length
    const parts = [
        read && `read ${read} ${read === 1 ? "thing" : "things"}`,
        searched.length && `searched ${times(searched.length)}`,
        other &&
            `${other} ${read || searched.length ? "other " : ""}${other === 1 ? "step" : "steps"}`,
    ].filter(Boolean)
    const title = parts.join(", ")
    const failed = steps.filter((step) => step.failed).length
    return (
        title.charAt(0).toUpperCase() +
        title.slice(1) +
        (failed ? ` · ${failed} found nothing` : "")
    )
}
