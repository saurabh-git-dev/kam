import type { Connection } from "@kam/api"
import { useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { Button } from "@kam/ui"
import { ChevronRight, Plus } from "@kam/ui/icons"
import { connectionsOptions } from "../../../../shared/api/hooks/pilot"
import { LastErrorNote } from "../../LastError"
import { Listed, Popup, StatusIcon, type Tone } from "../../SettingsParts"
import { Steps } from "../Kit/Layout"
import { AddService } from "./AddService"
import { ServiceDialog } from "./ServiceDialog"
import { SignInResult } from "./SignInResult"
import { productName } from "../../../../shared/lib/product"

/** Whether Pilot can use a service now, in words. */
function state(one: Connection): [Tone, string] {
    if (!one.enabled) return ["off", "Off"]
    if (!one.loadedAt) return ["waiting", "Tools not loaded yet"]
    const on = one.tools.filter((tool) => tool.on).length
    return [on ? "ok" : "waiting", on + " of " + one.tools.length + " tools allowed"]
}

/** The services that an admin set up for Pilot, each opening in a dialog. */
export function Services() {
    const list = useQuery(connectionsOptions())
    const [adding, setAdding] = useState(false)
    const [open, setOpen] = useState<string | null>(null)
    const chosen = list.data?.connections.find((one) => one.id === open)
    return (
        <>
            <div className="mb-4 flex flex-wrap items-start gap-3">
                <p className="min-w-60 flex-1 text-muted">
                    Let Pilot look things up in other systems, such as an error tracker or a
                    document store, through their MCP server. Pilot only reads there.
                </p>
                <Button onClick={() => setAdding(true)}>
                    <Plus aria-hidden />
                    Add service
                </Button>
            </div>
            <SignInResult />
            {list.data?.connections.length === 0 && (
                <Steps
                    label="Adding a service"
                    steps={[
                        {
                            title: "Find the service's MCP address",
                            about: "Its documentation names it; it often ends in /mcp.",
                        },
                        {
                            title: "Add it here",
                            about: "With a key, or by signing in, if the service asks for one.",
                        },
                        {
                            title: "Allow its tools",
                            about: `${productName} loads them; choose which Pilot may use and who.`,
                        },
                    ]}
                />
            )}
            <Listed
                list={list}
                empty={list.data?.connections.length === 0 && "No other services yet."}
            >
                {({ connections }) => (
                    <ul
                        aria-label="Services"
                        className="divide-y divide-line overflow-hidden rounded-xl border border-line bg-panel"
                    >
                        {connections.map((one) => {
                            const [tone, label] = state(one)
                            return (
                                <li key={one.id}>
                                    <button
                                        type="button"
                                        className="flex w-full items-center gap-3 px-4 py-3 text-left hover:bg-soft"
                                        onClick={() => setOpen(one.id)}
                                    >
                                        <StatusIcon tone={tone} label={label} />
                                        <span className="grid min-w-0 flex-1">
                                            <strong className="truncate">{one.name}</strong>
                                            <small className="truncate text-xs text-muted">
                                                {one.url}
                                            </small>
                                        </span>
                                        <LastErrorNote of={["service:" + one.id]} />
                                        <span className="hidden text-sm text-muted sm:inline">
                                            {label}
                                        </span>
                                        <ChevronRight
                                            size={16}
                                            aria-hidden
                                            className="text-muted"
                                        />
                                    </button>
                                </li>
                            )
                        })}
                    </ul>
                )}
            </Listed>
            <Popup value={adding ? list.data : null} onClose={() => setAdding(false)}>
                {({ callback }) => (
                    <AddService
                        callback={callback}
                        onDone={(id) => {
                            setAdding(false)
                            setOpen(id)
                        }}
                    />
                )}
            </Popup>
            <Popup value={chosen} wide onClose={() => setOpen(null)}>
                {(one) => (
                    <ServiceDialog one={one} about={list.data!} onGone={() => setOpen(null)} />
                )}
            </Popup>
        </>
    )
}
