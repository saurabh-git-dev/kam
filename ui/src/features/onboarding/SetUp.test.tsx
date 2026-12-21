import type { ShowSetupAnswer } from "@kam/api"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { render, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { authApi, showSetupOptions, signInOptionsOptions } from "../../shared/api/hooks/auth"
import { projectKeys } from "../../shared/api/hooks/projects"
import { settingsApi, showEmailOptions } from "../../shared/api/hooks/settings"
import { Refused } from "../../shared/lib/request"
import { meOf, renderSettings } from "../settings/testing"
import { SetUp } from "./SetUp"

vi.mock("@tanstack/react-router", async (original) => ({
    ...(await original<typeof import("@tanstack/react-router")>()),
    Navigate: ({ to }: { to: string }) => <p>Goes to {to}</p>,
}))

afterEach(() => vi.restoreAllMocks())

const button = (name: string) => screen.getByRole("button", { name })

function show(setup: ShowSetupAnswer) {
    vi.spyOn(authApi, "showSetup").mockResolvedValue(setup)
    render(
        <QueryClientProvider
            client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
        >
            <SetUp />
        </QueryClientProvider>,
    )
}

/** Signed in as Root at one of the later steps. */
function showStep(onboarding: string, known: [readonly unknown[], unknown][] = []) {
    const next = vi.spyOn(settingsApi, "setOnboarding").mockResolvedValue(undefined)
    renderSettings(<SetUp />, {
        me: meOf(["*"], { onboarding }),
        known: [
            [showSetupOptions().queryKey, { access: "closed", fresh: false }],
            [projectKeys.workspace("default"), []],
            [signInOptionsOptions().queryKey, { password: true, providers: [], reset: false }],
            ...known,
        ],
    })
    return next
}

describe("Setting up", () => {
    it("asks for no code on a new kam that is open", async () => {
        const setupRoot = vi
            .spyOn(authApi, "setupRoot")
            .mockRejectedValue(new Refused(409, "Too late."))
        show({ access: "open", fresh: true, openUntil: new Date(Date.now() + 9e5).toISOString() })
        expect(await screen.findByText(/^Setup is open until/)).toBeTruthy()
        await userEvent.click(button("Start new"))
        expect(screen.getByText("Step 2 of 6")).toBeTruthy()
        expect(screen.queryByLabelText(/Setup code/)).toBeNull()
        await userEvent.type(screen.getByLabelText("Name"), "Mara")
        await userEvent.type(screen.getByLabelText("Email"), "mara@example.com")
        await userEvent.type(screen.getByLabelText("Password"), "a long password")
        await userEvent.click(button("Create account"))
        expect((await screen.findByRole("alert")).textContent).toBe("Too late.")
        expect(setupRoot.mock.calls[0]![0]).toMatchObject({
            body: { name: "Mara", email: "mara@example.com", password: "a long password" },
        })
    })

    it("says what to do when it is locked, and looks again", async () => {
        show({ access: "locked", fresh: true })
        expect(await screen.findByRole("heading", { name: "Setup is locked" })).toBeTruthy()
        expect(screen.getByText(/opens again for 30 minutes/)).toBeTruthy()
        vi.spyOn(authApi, "showSetup").mockResolvedValue({ access: "open", fresh: true })
        await userEvent.click(button("Check again"))
        expect(await screen.findByRole("button", { name: "Start new" })).toBeTruthy()
    })

    it("asks for the code of the log on a kam that lost its Root, also to restore", async () => {
        show({ access: "code", fresh: false })
        await userEvent.click(await screen.findByRole("button", { name: "Create an account" }))
        expect(screen.getByLabelText(/Setup code/)).toBeTruthy()
        expect(screen.queryByText(/^Step/)).toBeNull()
        await userEvent.click(button("Back"))
        await userEvent.click(button("Restore from a backup"))
        expect(screen.getByLabelText(/Setup code/)).toBeTruthy()
    })
})

describe("Restoring at the setup", () => {
    it.each([true, false])("compares the key of the backup (the same: %s)", async (sameKey) => {
        vi.spyOn(authApi, "setupBackups").mockResolvedValue({
            items: [{ key: "a", name: "a", size: 1, at: "2026-12-01T10:00:00Z" }],
        } as never)
        vi.spyOn(authApi, "setupCheck").mockResolvedValue({
            createdAt: "2026-12-01T10:00:00Z",
            origin: "https://old.example.com",
            sameKey,
            version: "",
            summary: { instance: "Acme", people: 2, projects: 1, items: 3, wikiPages: 0, files: 0 },
            warnings: [],
        })
        const restore = vi.spyOn(authApi, "setupRestore").mockResolvedValue(undefined)
        show({ access: "open", fresh: true })
        await userEvent.click(await screen.findByRole("button", { name: "Restore from a backup" }))
        expect(screen.getByText(/must be the key of the/)).toBeTruthy()
        await userEvent.type(screen.getByLabelText(/Endpoint/), "https://s3.example.com")
        await userEvent.type(screen.getByLabelText("Bucket"), "kam")
        await userEvent.type(screen.getByLabelText("Access key"), "k")
        await userEvent.type(screen.getByLabelText("Secret key"), "s")
        await userEvent.click(button("Find backups"))
        await userEvent.click(await screen.findByRole("radio"))
        expect(screen.queryByLabelText(/Passphrase/)).toBeNull()
        await userEvent.click(button("Check backup"))
        const go = await screen.findByRole<HTMLButtonElement>("button", {
            name: "Restore this backup",
        })
        expect(go.disabled).toBe(!sameKey)
        if (!sameKey) await userEvent.click(screen.getByRole("checkbox"))
        await userEvent.click(go)
        expect(restore.mock.calls[0]![0]).toMatchObject({ body: { otherKey: !sameKey } })
    })
})

describe("The steps after the account", () => {
    it.each([
        ["team", "Your team", "email"],
        ["email", "Email", "project"],
        ["project", "First project", "people"],
    ])("goes on from %s without doing it", async (step, title, after) => {
        const next = showStep(step, [[showEmailOptions().queryKey, { on: false }]])
        expect(screen.getByRole("heading", { name: title })).toBeTruthy()
        await userEvent.click(button("Skip this step"))
        await waitFor(() => expect(next).toHaveBeenCalledWith({ body: { step: after } }))
    })

    it.each(["team", "email", "project", "people"])(
        "leaves for the start page from %s",
        async (step) => {
            const next = showStep(step, [[showEmailOptions().queryKey, { on: false }]])
            await userEvent.click(button("Skip and go to dashboard"))
            await waitFor(() => expect(next).toHaveBeenCalledWith({ body: { step: "card" } }))
            // Nothing follows the last step, so one way to skip it is enough.
            expect(!!screen.queryByRole("button", { name: "Skip this step" })).toBe(
                step !== "people",
            )
        },
    )

    it("saves the team's name first", async () => {
        const rename = vi.spyOn(settingsApi, "renameKam").mockResolvedValue(undefined)
        const next = showStep("team")
        const name = screen.getByLabelText("Name")
        await userEvent.clear(name)
        await userEvent.type(name, "Juniper")
        await userEvent.click(button("Continue"))
        await waitFor(() => expect(next).toHaveBeenCalled())
        expect(rename).toHaveBeenCalledWith({ body: { name: "Juniper" } })
    })

    it("goes on only once the test message went out", async () => {
        const send = vi
            .spyOn(settingsApi, "testEmail")
            .mockRejectedValueOnce(new Error("No route."))
        showStep("email", [
            [showEmailOptions().queryKey, { on: true, about: { from: "kam@x.test" } }],
        ])
        await userEvent.click(button("Send"))
        expect((await screen.findByRole("alert")).textContent).toBe("No route.")
        expect(screen.queryByRole("button", { name: "Continue" })).toBeNull()
        send.mockResolvedValue(undefined)
        await userEvent.click(button("Send"))
        expect(await screen.findByRole("button", { name: "Continue" })).toBeTruthy()
        expect(send).toHaveBeenLastCalledWith({ body: { to: "ada@example.com" } })
    })

    it("offers to go on when the project is there already", () => {
        showStep("project", [
            [projectKeys.workspace("default"), [{ id: "1", key: "WEB", name: "Website" }]],
        ])
        expect(screen.getByText("Website (WEB) is ready.")).toBeTruthy()
        expect(button("Continue")).toBeTruthy()
    })

    it("gives a link for a new person when there is no email, and can add another", async () => {
        vi.spyOn(settingsApi, "addPerson").mockResolvedValue({
            link: "https://kam.test/password#x",
            emailFailed: false,
        })
        showStep("people")
        await userEvent.type(screen.getByLabelText("Name"), "Tomas")
        await userEvent.type(screen.getByLabelText("Email"), "tomas@example.com")
        await userEvent.click(button("Add person"))
        expect(await screen.findByLabelText("Password link")).toBeTruthy()
        expect(button("Finish")).toBeTruthy()
        await userEvent.click(button("Invite another"))
        expect(button("Add person")).toBeTruthy()
    })

    it.each(["card", "done", undefined])("leaves for the start page at %s", (step) => {
        showStep(step as string)
        expect(screen.getByText("Goes to /")).toBeTruthy()
    })
})
