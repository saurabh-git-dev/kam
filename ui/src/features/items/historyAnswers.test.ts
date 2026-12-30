import type { Comment } from "@kam/api"
import { describe, expect, it } from "vitest"
import { commentParts } from "./historyAnswers"

const comment = (id: number, change: Partial<Comment> = {}): Comment => ({
    id,
    author: { id: "ada", name: "Ada" },
    body: "Text " + id,
    replyTo: null,
    answers: null,
    fromPilot: false,
    via: "",
    onBehalfOf: null,
    createdAt: "2026-12-20T10:00:00Z",
    editedAt: null,
    versions: 1,
    deleted: null,
    reactions: [],
    files: [],
    pilot: null,
    can: { edit: true, remove: true, restore: false, purge: false },
    ...change,
})

const asked = {
    status: "done" as const,
    answerId: 3,
    askedBy: { id: "ada", name: "Ada" },
    message: null,
    session: null,
    suggests: false,
    privateAnswer: null,
}

describe("Pilot's answers among the comments", () => {
    it("names who asked on Pilot's answers, earlier ones too, and not on a person's reply", () => {
        const { pilot } = commentParts([
            comment(1, { pilot: asked }),
            comment(2, {
                replyTo: 1,
                answers: 1,
                fromPilot: true,
                author: { id: "pilot", name: "Pilot" },
            }),
            comment(3, {
                replyTo: 1,
                answers: 1,
                fromPilot: true,
                author: { id: "pilot", name: "Pilot" },
            }),
            comment(4, { replyTo: 1, answers: 1, author: { id: "grace", name: "Grace" } }),
        ])
        expect(pilot.map((one) => [one.answerId, one.person])).toEqual([
            [3, "Ada"],
            [2, "Ada"],
        ])
    })
})
