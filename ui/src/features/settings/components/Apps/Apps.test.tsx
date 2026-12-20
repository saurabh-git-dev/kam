import type { HostBot, MachinesRow } from "@kam/api"
import { fireEvent, screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { codeHostsApi, listHostBotsOptions } from "../../../../shared/api/hooks/hostBots"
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
    const bot: HostBot = {
        host: "h1",
        kind: "github" as HostBot["kind"],
        name: "GitHub",
        mayComment: false,
        mentionable: false,
        personId: "b1",
    }

    it("lets a code host bot comment, from its switch", async () => {
        const set = vi.spyOn(codeHostsApi, "setHostBot").mockResolvedValue(undefined as never)
        renderSettings(<Bots />, { known: [[listHostBotsOptions().queryKey, [bot]]] })
        await userEvent.click(screen.getByRole("button", { name: /GitHub/ }))
        await userEvent.click(screen.getByRole("switch", { name: /^GitHub can comment/ }))
        await waitFor(() =>
            expect(set).toHaveBeenCalledWith({
                host: "h1",
                body: { mayComment: true, mentionable: false },
            }),
        )
    })
})
