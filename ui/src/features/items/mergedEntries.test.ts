import { describe, expect, it } from "vitest"
import { mergeComment } from "./mergedEntries"

describe("A merge comment", () => {
    it("parts its words from the link to the pull request", () => {
        expect(mergeComment("PR merged: [#1](https://github.com/acme/web/pull/1)")).toEqual({
            words: "PR merged",
            label: "#1",
            href: "https://github.com/acme/web/pull/1",
        })
        expect(
            mergeComment("MR merged: [!4](https://gitlab.example/acme/web/-/merge_requests/4)")
                .label,
        ).toBe("!4")
        expect(mergeComment("Pull request merged.")).toEqual({
            words: "Pull request merged",
            label: "",
            href: "",
        })
    })
})
