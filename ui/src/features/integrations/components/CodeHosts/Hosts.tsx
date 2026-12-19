import { useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { Button } from "@kam/ui"
import { ChevronRight, Plus } from "@kam/ui/icons"
import { listCodeHostsOptions } from "../../../../shared/api/hooks/codehosts"
import { LastErrorNote } from "../../../settings/LastError"
import {
    Advanced,
    count,
    Listed,
    Notes,
    Popup,
    Section,
    Step,
    Steps,
    Summary,
} from "../../../settings/SettingsParts"
import { AddHost } from "./AddHost"
import { codeHost, codeHostFamily, familyOf } from "../../../../providers/registry"
import { HostDialog } from "./HostDialog"
import { productName } from "../../../../shared/lib/product"

/** The hosts of one family that an admin connected: what is connected first, the steps while nothing is. */
export function Hosts({ family }: { family: string }) {
    const list = useQuery(listCodeHostsOptions())
    const own = list.data?.filter((one) => familyOf(one.kind)?.id === family) ?? []
    const { name, mergeRequests, token } = codeHostFamily(family)!
    const [open, setOpen] = useState<string | null>(null)
    const [adding, setAdding] = useState(false)
    return (
        <Section
            title={name}
            about={
                "Link issues, " +
                (mergeRequests ? "merge" : "pull") +
                " requests, branches and commits."
            }
            action={
                <Button onClick={() => setAdding(true)}>
                    <Plus aria-hidden />
                    {token!.button}
                </Button>
            }
        >
            <Listed list={list}>
                {() => (
                    <div className="grid gap-4">
                        <Summary
                            tone={own.length ? "ok" : "off"}
                            title={
                                own.length
                                    ? count(own.length, "host", "hosts") + " connected"
                                    : "Nothing is connected yet."
                            }
                        />
                        {own.length > 0 ? (
                            <ul
                                aria-label="Hosts"
                                className="divide-y divide-line overflow-hidden rounded-xl border border-line bg-panel"
                            >
                                {own.map((one) => (
                                    <li key={one.id}>
                                        <button
                                            type="button"
                                            className="flex w-full items-center gap-3 px-4 py-3 text-left hover:bg-soft"
                                            onClick={() => setOpen(one.id)}
                                        >
                                            <span className="min-w-0 flex-1">
                                                <strong>{one.name}</strong>
                                                <small className="block truncate text-xs text-muted">
                                                    {one.address}
                                                </small>
                                            </span>
                                            <LastErrorNote of={["host:" + one.id]} />
                                            <small className="text-xs text-muted">
                                                {codeHost(one.kind)!.name} ·{" "}
                                                {count(
                                                    one.repositories.length,
                                                    "repository",
                                                    "repositories",
                                                )}
                                            </small>
                                            <ChevronRight
                                                size={16}
                                                aria-hidden
                                                className="text-muted"
                                            />
                                        </button>
                                    </li>
                                ))}
                            </ul>
                        ) : (
                            <Steps label={"Connect " + name}>
                                <Step id={family} number={1} title="Make a token at the host">
                                    <p className="text-muted">
                                        Use an account that is {token!.admin}, {token!.adminRights}.
                                    </p>
                                </Step>
                                <Step id={family} number={2} title="Connect it here">
                                    <Button
                                        className="justify-self-start"
                                        onClick={() => setAdding(true)}
                                    >
                                        <Plus aria-hidden />
                                        {token!.button}
                                    </Button>
                                </Step>
                                <Step
                                    id={family}
                                    number={3}
                                    title="Choose repositories in each project"
                                />
                            </Steps>
                        )}
                        <Advanced className="" title="How it works">
                            <Notes
                                rows={[
                                    [
                                        "How",
                                        "Write a key such as ATL-42 in a title, a description, a branch name or a commit message.",
                                    ],
                                    [
                                        "Who sees it",
                                        "Each person links their own account. They only see links of repositories that they can open there.",
                                    ],
                                    [
                                        "Updates",
                                        `${productName} adds a webhook to each repository that you choose. The host must be able to reach ${productName}.`,
                                    ],
                                ]}
                            />
                        </Advanced>
                    </div>
                )}
            </Listed>
            <Popup value={adding} onClose={() => setAdding(false)}>
                {() => (
                    <AddHost
                        family={family}
                        onClose={() => setAdding(false)}
                        onMade={(id) => {
                            setAdding(false)
                            setOpen(id)
                        }}
                    />
                )}
            </Popup>
            <Popup wide value={own.find((one) => one.id === open)} onClose={() => setOpen(null)}>
                {(one) => <HostDialog one={one} onGone={() => setOpen(null)} />}
            </Popup>
        </Section>
    )
}
