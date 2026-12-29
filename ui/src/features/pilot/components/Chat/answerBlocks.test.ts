import { expect, test } from "vitest"
import type { Piece } from "../../pilotAnswer"
import { blocksOf, stepsTitle } from "./answerBlocks"

const step = (id: string, text: string, more = {}): Piece => ({ step: { id, text, ...more } })

test("a sub session, collectors and the advisor are cards, never folded with the lookups", () => {
    const parts = [
        step("1", "Read", { item: "ATL-1" }),
        step("2", "Started a sub session", { sub: "s1" }),
        step("3", "Started a sub session", { sub: "s2" }),
        step("4", "Sent collectors", { subs: ["c1", "c2"] }),
        step("5", "Asked the advisor", { advice: { question: "Q", answer: "A" } }),
        { text: "Done." },
    ]
    expect(blocksOf(parts, false).map((block) => block.kind)).toEqual([
        "steps",
        "subs",
        "subs",
        "advice",
        "text",
    ])
    const [, started, sent] = blocksOf(parts, false)
    expect(started).toMatchObject({ ids: ["s1", "s2"], collectors: false })
    expect(sent).toMatchObject({ ids: ["c1", "c2"], collectors: true })
})

test("a finished answer keeps its lookups and thoughts behind one line, and its cards in place", () => {
    const parts = [
        { thought: "Hm" },
        step("1", "Read", { item: "ATL-1" }),
        step("2", "Searched the wiki for “x”"),
        step("3", "Sent collectors", { subs: ["c1"] }),
        step("4", "Read a.go"),
        step("5", "Listed open work items", { failed: true }),
        { text: "Done." },
    ]
    const live = blocksOf(parts, false).map((block) => block.kind)
    expect(live).toEqual(["thoughts", "steps", "subs", "steps", "text"])
    const done = blocksOf(parts, true)
    expect(done.map((block) => block.kind)).toEqual(["lookups", "subs", "text"])
    expect(done[0]).toMatchObject({ steps: { length: 4 }, thoughts: { length: 1 } })
})

test("a sub session that could not start stays a step, and a plan shows once", () => {
    const parts = [
        step("1", "Started a sub session", { failed: true }),
        step("2", "Suggested changes", { suggests: true }),
        step("3", "Suggested changes", { suggests: true }),
    ]
    expect(blocksOf(parts, true)).toEqual([
        { kind: "steps", key: "1s", steps: [parts[0].step] },
        { kind: "plan", key: "2" },
    ])
})

test("a fold says what it holds", () => {
    const steps = [
        step("1", "Read", { item: "ATL-1" }).step!,
        step("2", "Read a.go").step!,
        step("3", "Searched the wiki for “x”").step!,
        step("4", "Listed open work items", { failed: true }).step!,
    ]
    expect(stepsTitle(steps)).toBe("Read 2 things, searched once, 1 other step · 1 found nothing")
    expect(stepsTitle([steps[3], steps[3]])).toBe("2 steps · 2 found nothing")
})
