import type { Bot, MachinesRow } from "@kam/api"
import { fireEvent, screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { botsApi, listBotsOptions } from "../../../../shared/api/hooks/bots"
import { listMachinesOptions, settingsApi } from "../../../../shared/api/hooks/settings"
import { inPopup, renderSettings } from "../../testing"
import { Bots } from "./Bots"
import { Machines } from "./Machines"
import { NewMachine } from "./NewMachine"

const machineOf = (change: Partial<MachinesRow> = {}): MachinesRow => ({
    id: "m1",
    name: "Deploy",
    permissions: ["project.read"],
    keyId: "abcdefghabcdefgh",
    keyCreatedAt: "2026-11-01T10:00:00Z",
    keyCreatedBy: "Ada",
    expiresAt: null,
    lastUsedAt: null,
    ...change,
})

afterEach(() => {
    vi.restoreAllMocks()
    sessionStorage.clear()
})

describe("Machine accounts", () => {
    it("shows how to set one up while there are none", () => {
        renderSettings(<Machines />, { known: [[listMachinesOptions().queryKey, []]] })
        expect(screen.getByRole("list", { name: "Set up a machine account" })).toBeTruthy()
        expect(screen.getByText("No machine accounts yet.")).toBeTruthy()
    })

    it("lists them, with no summary above", () => {
        renderSettings(<Machines />, {
            known: [
                [
                    listMachinesOptions().queryKey,
                    [
                        machineOf(),
                        machineOf({ id: "m2", name: "Sync", expiresAt: "2026-01-01T00:00:00Z" }),
                    ],
                ],
            ],
        })
        expect(screen.queryByLabelText("Now")).toBeNull()
        expect(screen.queryByRole("list", { name: "Set up a machine account" })).toBeNull()
        const list = screen.getByRole("list", { name: "Machine accounts" })
        expect(within(list).getAllByRole("button")).toHaveLength(2)
        expect(within(list).getAllByText("Open the project")).toHaveLength(2)
        expect(within(list).getByText("Key expired")).toBeTruthy()
        expect(within(list).getByText("Never expires")).toBeTruthy()
    })

    it("adds one and shows its key once", async () => {
        const save = vi
            .spyOn(settingsApi, "saveMachine")
            .mockResolvedValue({ id: "m9", key: "kam_m_abc_s3cret" } as never)
        renderSettings(inPopup(<NewMachine onClose={vi.fn()} />))
        fireEvent.change(screen.getByRole("textbox", { name: "Name", hidden: true }), {
            target: { value: "CI" },
        })
        fireEvent.submit(
            screen.getByRole("textbox", { name: "Name", hidden: true }).closest("form")!,
        )
        await waitFor(() =>
            expect(save).toHaveBeenCalledWith({
                body: { name: "CI", expiresOn: "", permissions: [] },
            }),
        )
        expect(await screen.findByDisplayValue("kam_m_abc_s3cret")).toBeTruthy()
    })
})

describe("Bots", () => {
    const bot: Bot = {
        id: "b1",
        personId: "p1",
        kind: "github",
        name: "GitHub",
        description: "Completes items when their pull requests are merged.",
        mentionable: false,
        access: "own",
        enabled: true,
    }

    it("shows what the bot's description says, and turns it off from its switch", async () => {
        const set = vi.spyOn(botsApi, "setBot").mockResolvedValue(undefined as never)
        renderSettings(<Bots />, { known: [[listBotsOptions().queryKey, [bot]]] })
        expect(screen.getByText("Has its own role in projects")).toBeTruthy()
        await userEvent.click(screen.getByRole("button", { name: /GitHub/ }))
        expect(screen.getByRole("switch", { name: /^Can’t be mentioned/ })).toHaveProperty(
            "disabled",
            true,
        )
        await userEvent.click(screen.getByRole("switch", { name: /^On/ }))
        await waitFor(() =>
            expect(set).toHaveBeenCalledWith({ bot: "b1", body: { enabled: false } }),
        )
    })
})
