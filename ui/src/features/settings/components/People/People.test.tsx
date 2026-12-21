import type { ListedPerson } from "@kam/api"
import { screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { listPeopleOptions, settingsApi } from "../../../../shared/api/hooks/settings"
import { inPopup, meOf, renderSettings } from "../../testing"
import { People } from "."
import { EditPerson } from "./EditPerson"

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

const dialogOf = (createdAt: string | null) =>
    renderSettings(
        inPopup(<EditPerson person={personOf({ createdAt })} others={[]} onClose={vi.fn()} />),
    )

const button = (name: string) => screen.getByRole("button", { name, hidden: true })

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

    it("signs someone out everywhere from the foot of their dialog", async () => {
        const signOut = vi.spyOn(settingsApi, "signOutPerson").mockResolvedValue(undefined as never)
        renderSettings(inPopup(<EditPerson person={personOf()} others={[]} onClose={vi.fn()} />))
        await userEvent.click(screen.getByRole("tab", { name: "Sign-in", hidden: true }))
        await userEvent.click(button("Sign out everywhere"))
        await waitFor(() => expect(signOut).toHaveBeenCalledWith({ person: "p2" }))
        expect(await screen.findByText("Signed out everywhere.")).toBeTruthy()
    })

    it("says when the account was made, if kam knows", () => {
        const { unmount } = dialogOf("2026-11-20T10:00:00Z")
        expect(screen.getByText(/^Created .*20.* · Active /)).toBeTruthy()
        unmount()
        dialogOf(null)
        expect(screen.getByText(/^Active /)).toBeTruthy()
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
        await userEvent.click(button("Deactivate…"))
        const ask = screen.getByRole("form", { name: "Deactivate Grace?", hidden: true })
        await userEvent.selectOptions(within(ask).getByRole("combobox", { hidden: true }), "p5")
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
