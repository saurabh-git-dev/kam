import type { Delivery, Webhook } from "@kam/api"
import { fireEvent, screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { listProjectsOptions } from "../../../../shared/api/hooks/projects"
import {
    listWebhooksOptions,
    webhookDeliveriesOptions,
    webhooksApi,
} from "../../../../shared/api/hooks/webhooks"
import { inPopup, renderSettings } from "../../testing"
import { Webhooks } from "."
import { AddWebhook } from "./AddWebhook"
import { Deliveries } from "./Deliveries"

const hookOf = (change: Partial<Webhook> = {}): Webhook => ({
    id: "w1",
    name: "n8n",
    url: "https://n8n.example.com/hook",
    enabled: true,
    events: ["item.created"],
    texts: false,
    allProjects: true,
    projects: [],
    failingSince: null,
    mine: true,
    owner: "Ada",
    ownerActive: true,
    stopped: "",
    ...change,
})

const deliveryOf = (change: Partial<Delivery> = {}): Delivery => ({
    id: "d1",
    event: "item.created",
    item: "ATL-1",
    createdAt: "2026-12-01T10:00:00Z",
    sentAt: null,
    dueAt: null,
    attempts: 0,
    status: 0,
    problem: "",
    ...change,
})

const project = (key: string, name: string, archivedAt: string | null = null) =>
    ({ key, name, archivedAt }) as never

afterEach(() => vi.restoreAllMocks())

describe("Webhooks", () => {
    it("leaves archived projects out and tells projects of one name apart by key", () => {
        renderSettings(inPopup(<AddWebhook onMade={vi.fn()} onClose={vi.fn()} />), {
            known: [
                [
                    listProjectsOptions().queryKey,
                    [
                        project("SF", "Storefront"),
                        project("WEB", "Storefront"),
                        project("OLD", "Old shop", "2026-11-01T10:00:00Z"),
                    ],
                ],
            ],
        })
        expect(screen.getByText("Storefront (SF)")).toBeTruthy()
        expect(screen.getByText("Storefront (WEB)")).toBeTruthy()
        expect(screen.queryByText(/Old shop/)).toBeNull()
    })

    it("shows how to set one up while there are none", () => {
        renderSettings(<Webhooks />, { known: [[listWebhooksOptions().queryKey, []]] })
        expect(screen.getByRole("list", { name: "Set up a webhook" })).toBeTruthy()
        expect(screen.getByText("No webhooks yet.")).toBeTruthy()
    })

    it("opens with which are in use and which are not arriving", () => {
        renderSettings(<Webhooks />, {
            known: [
                [
                    listWebhooksOptions().queryKey,
                    [
                        hookOf(),
                        hookOf({ id: "w2", failingSince: "2026-12-01T00:00:00Z" }),
                        hookOf({ id: "w3", enabled: false, stopped: "gone", mine: false }),
                    ],
                ],
            ],
        })
        const now = within(screen.getByLabelText("Now"))
        expect(now.getByText("In use").nextSibling?.textContent).toBe("2")
        expect(now.getByText("Not arriving").nextSibling?.textContent).toBe("1")
        const list = within(screen.getByRole("list", { name: "Webhooks" }))
        expect(list.getByText("Turned off by kam")).toBeTruthy()
        expect(list.getByText("Ada")).toBeTruthy()
    })

    it("adds a webhook with the events ticked", async () => {
        const add = vi
            .spyOn(webhooksApi, "addWebhook")
            .mockResolvedValue({ id: "w9", secret: "s" } as never)
        const onMade = vi.fn()
        renderSettings(inPopup(<AddWebhook onMade={onMade} onClose={vi.fn()} />), {
            known: [[listProjectsOptions().queryKey, []]],
        })
        const name = screen.getByRole("textbox", { name: "Name", hidden: true })
        fireEvent.change(name, { target: { value: "Zap" } })
        fireEvent.change(screen.getByRole("textbox", { name: /Address/, hidden: true }), {
            target: { value: "https://zap.example.com" },
        })
        fireEvent.submit(name.closest("form")!)
        await waitFor(() =>
            expect(add).toHaveBeenCalledWith({
                body: {
                    name: "Zap",
                    url: "https://zap.example.com",
                    events: ["item.created", "item.changed"],
                    texts: false,
                    allProjects: false,
                    projects: [],
                },
            }),
        )
        await waitFor(() => expect(onMade).toHaveBeenCalled())
    })

    it("says how each message went, and sends one again", async () => {
        const repeat = vi
            .spyOn(webhooksApi, "repeatWebhookDelivery")
            .mockResolvedValue(undefined as never)
        renderSettings(<Deliveries one={hookOf()} />, {
            known: [
                [
                    webhookDeliveriesOptions("w1").queryKey,
                    [
                        deliveryOf({ sentAt: "2026-12-01T10:00:01Z" }),
                        deliveryOf({ id: "d2", attempts: 2, status: 500 }),
                    ],
                ],
            ],
        })
        expect(screen.getByText("Arrived")).toBeTruthy()
        expect(screen.getByText("Refused (500)")).toBeTruthy()
        await userEvent.click(screen.getAllByRole("button", { name: "Send again" })[1])
        await waitFor(() => expect(repeat).toHaveBeenCalledWith({ webhook: "w1", delivery: "d2" }))
    })
})
