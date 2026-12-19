import type { ListProvidersAnswer, ShowRulesAnswer } from "@kam/api"
import { fireEvent, screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import {
    listProvidersOptions,
    settingsApi,
    showRulesOptions,
} from "../../../../shared/api/hooks/settings"
import { inPopup, renderSettings } from "../../testing"
import { EditProvider } from "./EditProvider"
import { SignInMethods } from "."
import { newProvider } from "./providerKinds"

const rules = {
    passwordLogin: true,
    stepApp: true,
    stepPasskey: false,
    stepEmail: false,
    passkeysWork: true,
    emailWorks: false,
    twoStepRequired: false,
    rootTwoStep: true,
    mcp: true,
    ownApps: false,
    calendarLinks: false,
} as unknown as ShowRulesAnswer

const providers = (list: Partial<ListProvidersAnswer["providers"][number]>[]) =>
    ({
        providers: list.map((one, i) => ({
            ...newProvider("google"),
            id: "g" + i,
            people: 2,
            ...one,
        })),
        redirectUrls: { google: "https://kam.test/sso/google", github: "", oidc: "" },
    }) as ListProvidersAnswer

// The provider form is in a dialog, which jsdom counts as hidden.
const button = (name: string) => screen.getByRole("button", { name, hidden: true })

afterEach(() => vi.restoreAllMocks())

describe("Sign-in methods", () => {
    it("opens with what is on now", () => {
        renderSettings(<SignInMethods />, {
            known: [
                [showRulesOptions().queryKey, rules],
                [listProvidersOptions().queryKey, providers([{}, { enabled: false }])],
            ],
        })
        const now = screen.getByLabelText("Now")
        expect(within(now).getByText("Authenticator app")).toBeTruthy()
        expect(within(now).getByText("1 of 2 on")).toBeTruthy()
        expect(
            within(screen.getByRole("list", { name: "Providers" })).getAllByRole("button"),
        ).toHaveLength(2)
    })

    it("shows the steps to add single sign-on while there is no provider", () => {
        renderSettings(<SignInMethods />, {
            known: [
                [showRulesOptions().queryKey, rules],
                [listProvidersOptions().queryKey, providers([])],
            ],
        })
        const steps = screen.getByRole("list", { name: "Add single sign-on" })
        expect(within(steps).getAllByRole("listitem")).toHaveLength(3)
    })

    it("turns password sign-in off with the rules it has", async () => {
        const save = vi.spyOn(settingsApi, "saveRules").mockResolvedValue(undefined as never)
        renderSettings(<SignInMethods />, {
            known: [
                [showRulesOptions().queryKey, rules],
                [listProvidersOptions().queryKey, providers([])],
            ],
        })
        await userEvent.click(screen.getByRole("switch", { name: /Username and password/ }))
        await waitFor(() =>
            expect(save).toHaveBeenCalledWith({ body: { ...rules, passwordLogin: false } }),
        )
    })

    it("adds a provider tab by tab, then creates and tests it", async () => {
        const add = vi.spyOn(settingsApi, "addProvider").mockResolvedValue({ id: "g9" } as never)
        const test = vi.spyOn(settingsApi, "testProvider").mockResolvedValue(undefined as never)
        renderSettings(
            inPopup(
                <EditProvider
                    provider={newProvider("google")}
                    redirectUrl="https://kam.test/sso"
                    onClose={vi.fn()}
                />,
            ),
        )
        expect(button("Copy authorized redirect uri")).toBeTruthy()
        fireEvent.change(screen.getByRole("textbox", { name: "Client ID", hidden: true }), {
            target: { value: "client-1" },
        })
        await userEvent.click(button("Next"))
        await userEvent.click(button("Next"))
        await userEvent.click(button("Create and test"))
        await waitFor(() => expect(test).toHaveBeenCalledWith({ provider: "g9" }))
        expect(add.mock.calls[0][0].body).toMatchObject({
            kind: "google",
            name: "Google",
            clientId: "client-1",
            createPeople: false,
        })
        expect(await screen.findByText("Saved. kam can read the provider’s settings.")).toBeTruthy()
    })
})
