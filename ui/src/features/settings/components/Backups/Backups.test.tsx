import type { BackupRun, Problem, Settings, ShowBackupsAnswer } from "@kam/api"
import { fireEvent, screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import {
    listBackupsOptions,
    settingsApi,
    showBackupsOptions,
} from "../../../../shared/api/hooks/settings"
import { Refused } from "../../../../shared/lib/request"
import { inPopup, renderSettings } from "../../testing"
import { Backups } from "."
import { RestoreDialog } from "./RestoreDialog"

const settingsOf = (change: Partial<Settings> = {}): Settings => ({
    database: {
        endpoint: "https://s3.example.com",
        bucket: "kam",
        region: "",
        prefix: "",
        addressing: "path",
        accessKey: "k",
        hasSecret: true,
    } as Settings["database"],
    databaseEveryHours: 12,
    databaseOn: true,
    fileStorage: "",
    files: null,
    filesEveryHours: 12,
    filesOn: false,
    filesSameStorage: true,
    keepBy: "days",
    keepCount: 10,
    keepDays: 14,
    ...change,
})

const runOf = (change: Partial<BackupRun> = {}): BackupRun => ({
    kind: "database",
    detail: "",
    error: "",
    okAt: null,
    startedAt: null,
    finishedAt: null,
    requestedAt: null,
    ...change,
})

const pageOf = (settings: Settings, runs: BackupRun[]) =>
    ({ settings, runs, restore: {} }) as ShowBackupsAnswer

afterEach(() => vi.restoreAllMocks())

const backup = { key: "a", name: "a", size: 1, at: "2026-12-01T10:00:00Z" }

const press = (name: string) => userEvent.click(screen.getByRole("button", { name, hidden: true }))

async function checkBackup(sameKey: boolean) {
    vi.spyOn(settingsApi, "checkRestore").mockResolvedValue({
        createdAt: "2026-12-01T10:00:00Z",
        instance: "Acme",
        origin: "https://old.example.com",
        sameKey,
        version: "0.2.0",
        summary: { instance: "Acme", people: 2, projects: 1, items: 3, wikiPages: 0, files: 0 },
        warnings: [],
    })
    const restore = vi.spyOn(settingsApi, "restore").mockResolvedValue(undefined)
    renderSettings(inPopup(<RestoreDialog backup={backup} onClose={() => {}} />))
    expect(screen.getByText(/must be the key of the/)).toBeTruthy()
    await press("Check backup")
    return restore
}

describe("Restoring a backup", () => {
    it("says that the key fits", async () => {
        const restore = await checkBackup(true)
        expect(await screen.findByText(/has the same key as the backup/)).toBeTruthy()
        expect(screen.getByText(/with kam 0\.2\.0/)).toBeTruthy()
        expect(screen.queryByRole("checkbox", { hidden: true })).toBeNull()
        fireEvent.change(screen.getByRole("textbox", { hidden: true }), {
            target: { value: "Acme" },
        })
        await press("Replace all data")
        await waitFor(() => expect(restore).toHaveBeenCalled())
        expect(restore.mock.calls[0]![0]).toMatchObject({ body: { otherKey: false } })
    })

    it("goes on with another key only when the person says so", async () => {
        const restore = await checkBackup(false)
        expect(await screen.findByText(/has another key than the backup/)).toBeTruthy()
        expect(screen.queryByText(/Everything in it works/)).toBeNull()
        const go = screen.getByRole<HTMLButtonElement>("button", {
            name: "Replace all data",
            hidden: true,
        })
        expect(screen.queryByRole("textbox", { hidden: true })).toBeNull()
        expect(go.disabled).toBe(true)
        await userEvent.click(screen.getByLabelText(/without the saved keys and tokens/))
        fireEvent.change(screen.getByRole("textbox", { hidden: true }), {
            target: { value: "Acme" },
        })
        await userEvent.click(go)
        await waitFor(() => expect(restore).toHaveBeenCalled())
        expect(restore.mock.calls[0]![0]).toMatchObject({ body: { otherKey: true } })
    })
})

describe("A backup of an older version", () => {
    it("asks for its passphrase once the server says that it is encrypted", async () => {
        const check = vi.spyOn(settingsApi, "checkRestore").mockRejectedValue(
            new Refused(422, "Type the passphrase it was made with.", {
                errors: [{ pointer: "#/passphrase", detail: "Type it." }],
            } as Problem),
        )
        renderSettings(inPopup(<RestoreDialog backup={backup} onClose={() => {}} />))
        expect(screen.queryByLabelText(/Passphrase/)).toBeNull()
        await press("Check backup")
        fireEvent.change(await screen.findByLabelText(/Passphrase/), {
            target: { value: "a long passphrase" },
        })
        await press("Check backup")
        await waitFor(() => expect(check).toHaveBeenCalledTimes(2))
        expect(check.mock.calls[1]![0]).toMatchObject({
            body: { key: "a", passphrase: "a long passphrase" },
        })
    })
})

describe("Backups", () => {
    it("shows setting up as steps while there is no storage", () => {
        renderSettings(<Backups />, {
            known: [[showBackupsOptions().queryKey, pageOf(settingsOf({ database: null }), [])]],
        })
        expect(screen.queryByLabelText("Now")).toBeNull()
        expect(screen.getByRole("list", { name: "Set up backups" })).toBeTruthy()
        expect(screen.getByRole("button", { name: "Set up backups" })).toBeTruthy()
    })

    it("opens with how each kind is doing, and keeps the schedule folded away", async () => {
        const now = vi.spyOn(settingsApi, "backUpNow").mockResolvedValue(undefined as never)
        renderSettings(<Backups />, {
            known: [
                [
                    showBackupsOptions().queryKey,
                    pageOf(settingsOf(), [
                        runOf({
                            error: "Access denied",
                            startedAt: "2026-12-01T10:00:00Z",
                            finishedAt: "2026-12-01T10:01:00Z",
                        }),
                        runOf({ kind: "files" }),
                    ]),
                ],
                [listBackupsOptions().queryKey, []],
            ],
        })
        const status = within(screen.getByRole("list", { name: "Backups now" }))
        expect(screen.getByText(/Backup files are not encrypted/)).toBeTruthy()
        expect(status.getByText("Failing")).toBeTruthy()
        expect(screen.getByText(/is not in the backups/)).toBeTruthy()
        expect(status.getByText(/Access denied/)).toBeTruthy()
        expect(status.getByText(/This server keeps no files/)).toBeTruthy()
        expect(screen.getByRole("button", { name: "Schedule" }).getAttribute("aria-expanded")).toBe(
            "false",
        )
        await userEvent.click(screen.getByRole("button", { name: "Back up now" }))
        await waitFor(() => expect(now).toHaveBeenCalledTimes(1))
        expect(now).toHaveBeenCalledWith({ body: { kind: "database" } })
    })
})
