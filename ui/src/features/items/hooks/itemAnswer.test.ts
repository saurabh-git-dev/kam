import type { ModelFile } from "@kam/api"
import { expect, it } from "vitest"
import { fileRow } from "./itemAnswer"

it("lists below the description only files that no text or comment shows", () => {
    const file = { id: "f1", name: "shot.png", addedBy: { id: "p1", name: "Ada" } } as ModelFile
    expect(fileRow(file, 0).standalone).toBe(true)
    expect(fileRow(file, 0, true).standalone).toBe(false)
    expect(fileRow(file, 7).standalone).toBe(false)
})
