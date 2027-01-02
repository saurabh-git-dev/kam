import type { ListedPerson } from "@kam/api"
import { fireEvent, screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { signInOptionsOptions } from "../../../../shared/api/hooks/auth"
import { listPeopleOptions, settingsApi } from "../../../../shared/api/hooks/settings"
import { ConfirmDialog } from "../../../../shared/components/Confirm"
import { inPopup, meOf, renderSettings } from "../../testing"
import { People } from "."
import { EditPerson } from "./EditPerson"
import { NewPerson } from "./NewPerson"

const personOf = (change: Partial<ListedPerson> = {}) =>
    ({
        id: "p2",
        name: "Grace",
        email: "grace@example.com",
        username: "grace",
        role: "member",
        active: true,
        deleted: false,
        createdAt: "2026-11-20T10:00:00Z",
        seenAt: "2026-12-01T10:00:00Z",
        providers: [],
        hasPassword: true,
        passwordAllowed: true,
        hasProvider: false,
        twoStep: false,
        fromProvider: false,
        openItems: 0,
        ...change,
    }) as ListedPerson

const dialogOf = (createdAt: string) =>
    renderSettings(
        inPopup(<EditPerson person={personOf({ createdAt })} others={[]} onClose={vi.fn()} />),
    )

const withEmail = (reset: boolean) => ({
    known: [[signInOptionsOptions().queryKey, { password: true, providers: [], reset }]] as never,
})

const openSignIn = async (reset: boolean) => {
    const shown = renderSettings(
        <>
            {inPopup(<EditPerson person={personOf()} others={[]} onClose={vi.fn()} />)}
            <ConfirmDialog />
        </>,
        withEmail(reset),
    )
    await userEvent.click(button("Sign-in"))
    return shown
}

const addGrace = async () => {
    // The dialog takes the focus while it opens, which would cut typed text short.
    fireEvent.change(screen.getByLabelText("Name"), { target: { value: "Grace" } })
    fireEvent.change(screen.getByLabelText("Email"), { target: { value: "grace@example.com" } })
    await userEvent.click(button("Add person"))
}

const button = (name: string) => screen.getByRole("button", { name, hidden: true })
// The last section, whose name ends with the count of sessions once they load.
const sessions = () => screen.getByRole("button", { name: /^Sessions/, hidden: true })

afterEach(() => vi.restoreAllMocks())

describe("People", () => {
    it("lists people with no summary above, and finds them by name", async () => {
        renderSettings(<People />, {
            known: [
                [
                    listPeopleOptions().queryKey,
                    [
                        personOf(),
                        personOf({ id: "p3", name: "Linus", role: "", seenAt: "" }),
                        personOf({ id: "p4", name: "Ken", active: false }),
                    ],
                ],
            ],
        })
        expect(screen.queryByLabelText("Now")).toBeNull()
        const list = screen.getByRole("list", { name: "People" })
        expect(within(list).getAllByRole("button")).toHaveLength(3)
        await userEvent.type(screen.getByRole("searchbox", { name: "Find a person" }), "lin")
        expect(within(list).getAllByRole("button")).toHaveLength(1)
        expect(screen.getByText("1 person of 3")).toBeTruthy()
    })

    it("signs someone out everywhere from their sessions", async () => {
        const signOut = vi.spyOn(settingsApi, "signOutPerson").mockResolvedValue(undefined as never)
        renderSettings(inPopup(<EditPerson person={personOf()} others={[]} onClose={vi.fn()} />))
        await userEvent.click(sessions())
        await userEvent.click(button("Sign out everywhere"))
        await waitFor(() => expect(signOut).toHaveBeenCalledWith({ person: "p2" }))
        expect(await screen.findByText("Signed out everywhere.")).toBeTruthy()
    })

    it("emails a password link, only when kam can send email", async () => {
        const send = vi
            .spyOn(settingsApi, "emailPasswordLink")
            .mockResolvedValue(undefined as never)
        const { unmount } = await openSignIn(false)
        expect(button("Reset link")).toBeTruthy()
        expect(screen.queryByRole("button", { name: "Email link", hidden: true })).toBeNull()
        unmount()
        await openSignIn(true)
        await userEvent.click(button("Email link"))
        expect(screen.getByText(/It goes to grace@example.com/)).toBeTruthy()
        expect(send).not.toHaveBeenCalled()
        await userEvent.click(button("Send email"))
        await waitFor(() => expect(send).toHaveBeenCalledWith({ person: "p2" }))
        expect(
            await screen.findByText("Emailed a password link to grace@example.com."),
        ).toBeTruthy()
    })

    it("asks before it makes a reset link", async () => {
        const make = vi
            .spyOn(settingsApi, "personPasswordLink")
            .mockResolvedValue({ link: "https://kam.test/password#x" })
        await openSignIn(true)
        await userEvent.click(button("Reset link"))
        // The question's own Cancel, above the dialog's in the footer.
        await userEvent.click(screen.getAllByRole("button", { name: "Cancel", hidden: true })[0])
        expect(make).not.toHaveBeenCalled()
        await userEvent.click(button("Reset link"))
        await userEvent.click(button("Make link"))
        expect(await screen.findByLabelText("Password link")).toBeTruthy()
        expect(make).toHaveBeenCalledOnce()
    })

    it("invites a new person by email, and gives a link when the message fails", async () => {
        const add = vi
            .spyOn(settingsApi, "addPerson")
            .mockResolvedValue({ link: "", emailFailed: false } as never)
        const { unmount } = renderSettings(
            inPopup(<NewPerson onClose={vi.fn()} />),
            withEmail(true),
        )
        await addGrace()
        expect(await screen.findByText(/sent an invitation to grace@example.com/)).toBeTruthy()
        expect(add.mock.calls[0]![0]).toMatchObject({ body: { invite: true } })
        unmount()
        add.mockResolvedValue({ link: "https://kam.test/password#x", emailFailed: true } as never)
        renderSettings(inPopup(<NewPerson onClose={vi.fn()} />), withEmail(true))
        await addGrace()
        expect((await screen.findByText(/could not be sent/)).textContent).toContain("link below")
        expect(screen.getByLabelText("Password link")).toBeTruthy()
    })

    it("offers no invitation without email, and says why", () => {
        renderSettings(inPopup(<NewPerson onClose={vi.fn()} />), withEmail(false))
        // The first is kam's checkbox; the second the hidden input it sends with the form.
        const [box] = screen.getAllByRole("checkbox", { hidden: true })
        expect([box.getAttribute("aria-checked"), box.getAttribute("aria-disabled")]).toEqual([
            "false",
            "true",
        ])
        expect(screen.getByText(/Email is not set up/)).toBeTruthy()
    })

    it("says when the account was made", () => {
        dialogOf("2026-11-20T10:00:00Z")
        expect(screen.getByText(/^Created .*20.* · Active /)).toBeTruthy()
    })

    it("asks before deactivating, and hands open items over", async () => {
        const deactivate = vi
            .spyOn(settingsApi, "deactivatePerson")
            .mockResolvedValue({ moved: 2 } as never)
        renderSettings(
            inPopup(
                <EditPerson
                    person={personOf({ openItems: 2 })}
                    others={[personOf({ id: "p5", name: "Ada" })]}
                    onClose={vi.fn()}
                />,
            ),
        )
        await userEvent.click(sessions())
        await userEvent.click(button("Deactivate…"))
        const ask = screen.getByRole("form", { name: "Deactivate Grace?", hidden: true })
        await userEvent.click(
            within(ask).getByRole("button", { name: "Give their open items to", hidden: true }),
        )
        await userEvent.click(screen.getByRole("option", { name: "Ada", hidden: true }))
        await userEvent.click(within(ask).getByRole("button", { name: "Deactivate", hidden: true }))
        await waitFor(() =>
            expect(deactivate).toHaveBeenCalledWith({ person: "p2", body: { handTo: "p5" } }),
        )
        expect(await screen.findByText("Deactivated. 2 items were handed over.")).toBeTruthy()
    })

    it("lets nobody change an account that can do more than they can", () => {
        renderSettings(
            inPopup(
                <EditPerson person={personOf({ role: "root" })} others={[]} onClose={vi.fn()} />,
            ),
            { me: meOf(["people.manage"]) },
        )
        expect(screen.queryByRole("button", { name: "Save", hidden: true })).toBeNull()
        expect(screen.queryByRole("button", { name: "Deactivate…", hidden: true })).toBeNull()
        expect(
            screen.queryByRole("button", { name: "Sign out everywhere", hidden: true }),
        ).toBeNull()
    })
})
