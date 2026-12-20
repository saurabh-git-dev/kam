import { render, screen } from "@testing-library/react"
import { describe, expect, it } from "vitest"
import { RightsPicker, rightsText } from "./AppRights"

describe("What an app may do", () => {
    it("lists only what the server offers, in the words of the roles", () => {
        render(
            <RightsPicker
                value={["project.read"]}
                can={["project.read", "wiki.write"]}
                onChange={() => {}}
            />,
        )
        expect(screen.getByText("Open the project")).toBeTruthy()
        expect(screen.getByText("Write in the wiki")).toBeTruthy()
        expect(screen.queryByText("Work on items")).toBeNull()
        expect(screen.queryByText("Manage roles")).toBeNull()
    })

    it("says in short what a choice does", () => {
        expect(rightsText(["project.read", "wiki.read"])).toBe("Only reads")
        expect(rightsText(["project.read", "items.write", "comments.write"])).toBe(
            "Reads, works on items and comments",
        )
    })
})
