import type { ReleasesAnswer } from "@kam/api"
import { screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { releasesOptions, settingsApi } from "../../../../shared/api/hooks/settings"
import { meOf, renderSettings } from "../../testing"
import { ReleaseDialog } from "./ReleaseDialog"
import { ReleaseDot } from "./ReleaseDot"

afterEach(() => vi.restoreAllMocks())

const release = {
    version: "0.5.0",
    publishedAt: "2026-12-20T10:00:00Z",
    url: "https://github.com/owner/name/releases/tag/v0.5.0",
}

const stateOf = (change: Partial<ReleasesAnswer> = {}): ReleasesAnswer => ({
    running: "0.4.0",
    isRelease: true,
    on: true,
    newer: false,
    latest: { ...release, version: "0.4.0" },
    checkedAt: new Date().toISOString(),
    ...change,
})

const showDot = (state: ReleasesAnswer, permissions = ["*"]) =>
    renderSettings(<ReleaseDot />, {
        me: meOf(permissions),
        known: [[releasesOptions().queryKey, state]],
    })

const showDialog = (state: ReleasesAnswer) =>
    renderSettings(<ReleaseDialog onClose={() => {}} />, {
        known: [[releasesOptions().queryKey, state]],
    })

describe("ReleaseDot", () => {
    it("is green and says so when a newer release exists", () => {
        showDot(stateOf({ newer: true, latest: release }))
        const dot = screen.getByRole("button", { name: "Version 0.5.0 is available" })
        expect(dot.querySelector("[data-newer]")).not.toBeNull()
    })

    it("is grey when up to date", () => {
        showDot(stateOf())
        const dot = screen.getByRole("button", { name: "Version 0.4.0: up to date" })
        expect(dot.querySelector("[data-newer]")).toBeNull()
    })

    it("takes the warning colour and names the failure when the last check failed", () => {
        showDot(stateOf({ failure: "unreachable", failureText: "GitHub could not be reached." }))
        const dot = screen.getByRole("button", {
            name: "Version 0.4.0: the last check failed. GitHub could not be reached.",
        })
        expect(dot.querySelector(".bg-warn")).not.toBeNull()
    })

    it("is grey and does not claim to be up to date when the check is switched off", () => {
        showDot(stateOf({ on: false, latest: undefined, checkedAt: undefined }))
        expect(screen.getByRole("button", { name: "Version 0.4.0" })).toBeTruthy()
    })

    it("is not there for someone who may not change the server's settings", () => {
        showDot(stateOf({ newer: true }), ["people.manage"])
        expect(screen.queryByRole("button")).toBeNull()
    })
})

describe("ReleaseDialog", () => {
    it("shows the new version, its date and its page", () => {
        showDialog(stateOf({ newer: true, latest: release }))
        expect(screen.getByText("A new version is available.", { exact: false })).toBeTruthy()
        const link = screen.getByRole("link", { name: /See the release on GitHub/, hidden: true })
        expect(link.getAttribute("href")).toBe(release.url)
        expect(link.getAttribute("target")).toBe("_blank")
        expect(
            screen.getByText(/The newest release is v0.5.0/).querySelector("time"),
        ).not.toBeNull()
    })

    it("says up to date with when it was checked", () => {
        showDialog(stateOf())
        expect(screen.getByText("Up to date.")).toBeTruthy()
        expect(screen.getByText(/Last checked/).textContent).toContain("just now")
    })

    it("says plainly that the last check failed, and why", () => {
        showDialog(stateOf({ failure: "unreachable", failureText: "GitHub could not be reached." }))
        expect(screen.getByRole("status", { hidden: true }).textContent).toBe(
            "The last check failed: GitHub could not be reached.",
        )
        expect(screen.queryByText("Up to date.")).toBeNull()
    })

    it("says the server switched the check off, and offers no check", () => {
        showDialog(stateOf({ on: false, latest: undefined, checkedAt: undefined }))
        expect(screen.getByText(/switched off/).textContent).toContain("KAM_RELEASE_CHECK=off")
        expect(screen.queryByRole("button", { name: "Check now", hidden: true })).toBeNull()
    })

    it("says a build that is not a release cannot be compared", () => {
        showDialog(stateOf({ running: "dev", isRelease: false, latest: release }))
        expect(screen.getByText(/is not a release/)).toBeTruthy()
        expect(screen.getByText(/The newest release is v0.5.0/)).toBeTruthy()
    })

    it("asks again with refetch and shows the answer", async () => {
        const answer = stateOf({ newer: true, latest: release })
        const show = vi.spyOn(settingsApi, "showReleases").mockResolvedValue(answer)
        showDialog(stateOf())
        await userEvent.click(screen.getByRole("button", { name: "Check now", hidden: true }))
        expect(show).toHaveBeenCalledWith({ refetch: true })
        await waitFor(() =>
            expect(screen.getByText("A new version is available.", { exact: false })).toBeTruthy(),
        )
    })

    it("shows a failed request instead of dropping it", async () => {
        vi.spyOn(settingsApi, "showReleases").mockRejectedValue(
            new Error("The server could not be reached."),
        )
        showDialog(stateOf())
        await userEvent.click(screen.getByRole("button", { name: "Check now", hidden: true }))
        await waitFor(() =>
            expect(screen.getByText(/The server could not be reached/)).toBeTruthy(),
        )
    })
})
