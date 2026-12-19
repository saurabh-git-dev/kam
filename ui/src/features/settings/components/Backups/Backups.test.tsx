import type { BackupRun, Settings, ShowBackupsAnswer } from "@kam/api"
import { screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import {
    listBackupsOptions,
    settingsApi,
    showBackupsOptions,
} from "../../../../shared/api/hooks/settings"
import { renderSettings } from "../../testing"
import { Backups } from "."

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
    hasPassphrase: true,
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

describe("Backups", () => {
    it("shows setting up as steps while there is no storage", () => {
        renderSettings(<Backups />, {
            known: [[showBackupsOptions().queryKey, pageOf(settingsOf({ database: null }), [])]],
        })
        expect(within(screen.getByLabelText("Now")).getByText("Not set up")).toBeTruthy()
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
        expect(status.getByText("Failing")).toBeTruthy()
        expect(status.getByText(/Access denied/)).toBeTruthy()
        expect(status.getByText(/This server keeps no files/)).toBeTruthy()
        expect(
            screen
                .getByRole("button", { name: "Schedule and passphrase" })
                .getAttribute("aria-expanded"),
        ).toBe("false")
        await userEvent.click(screen.getByRole("button", { name: "Back up now" }))
        await waitFor(() => expect(now).toHaveBeenCalledTimes(1))
        expect(now).toHaveBeenCalledWith({ body: { kind: "database" } })
    })
})
