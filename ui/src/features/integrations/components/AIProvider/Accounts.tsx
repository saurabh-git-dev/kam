import type { Account } from "@kam/api"
import { useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { Button } from "@kam/ui"
import { ArrowDown, ArrowUp, Pencil, RefreshCw, Trash2 } from "@kam/ui/icons"
import {
    checkAccountOptions,
    listAccountsOptions,
    listModelsOptions,
    orderAccountsOptions,
    removeAccountOptions,
} from "../../../../shared/api/hooks/ai"
import { AppLink } from "../../../../shared/components/AppLink"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { fullText } from "../../../../shared/lib/dates"
import { confirm } from "../../../../shared/lib/confirm"
import { usePilotSettingsSave } from "../../../settings/hooks/usePilotSettingsSave"
import {
    IconAction,
    List,
    Listed,
    Row,
    RowText,
    StatusIcon,
    Step,
    Steps,
    Summary,
} from "../../../settings/SettingsParts"
import { failures, type AIProviderPage } from "../../../settings/components/PilotSettings/providers"
import { AccountDialog } from "./AccountDialog"

/** What an account says about itself in one line: why it failed, or its key and models. */
function facts(account: Account) {
    if (account.failure) {
        const last = account.failedAt ? " Last tried " + fullText(account.failedAt) + "." : ""
        return failures[account.failure] + last
    }
    const count = account.models.length
    const which = account.allModels ? "every model" : count === 1 ? "1 model" : count + " models"
    return "Key ends in " + account.keyHint + " · May use " + which
}

function AccountState({ account }: { account: Account }) {
    if (!account.enabled) return <StatusIcon tone="off" label="Off" />
    if (account.failure) return <StatusIcon tone="failed" label="Has a problem" />
    return <StatusIcon tone="ok" label="On" />
}

function Now({ label, list }: { label: string; list: Account[] }) {
    const on = list.filter((one) => one.enabled)
    const working = on.filter((one) => !one.failure).length
    if (on.length === 0)
        return <Summary tone="off" title={"Every account of " + label + " is off"} />
    if (working === 0)
        return (
            <Summary tone="failed" title={"No account of " + label + " works"}>
                The next question tries them again.
            </Summary>
        )
    return (
        <Summary tone="ok" title={"Pilot can use " + label}>
            {working === 1 ? "1 account works." : working + " accounts work."}
        </Summary>
    )
}

export function Accounts({ about }: { about: AIProviderPage }) {
    const accounts = useQuery(listAccountsOptions(about.id))
    const models = useQuery(listModelsOptions(about.id))
    const [editing, setEditing] = useState<{ account?: Account } | null>(null)
    const order = usePilotSettingsSave(orderAccountsOptions(about.id))
    const check = usePilotSettingsSave(checkAccountOptions(about.id))
    const remove = usePilotSettingsSave(removeAccountOptions(about.id))
    const dialog = (
        <AccountDialog
            about={about}
            value={editing}
            models={models.data ?? []}
            onClose={() => setEditing(null)}
        />
    )
    return (
        <Listed list={accounts}>
            {(list) => {
                if (list.length === 0)
                    return (
                        <>
                            <Summary tone="off" title="Not set up">
                                Pilot does not use {about.label} yet.
                            </Summary>
                            <Steps label={"Set up " + about.label}>
                                <Step number={1} title="Create a key">
                                    <p className="text-ink-faint">{about.keys}</p>
                                </Step>
                                <Step number={2} title="Add it as an account">
                                    <Button
                                        variant="outline"
                                        className="justify-self-start"
                                        onClick={() => setEditing({})}
                                    >
                                        Add account
                                    </Button>
                                </Step>
                            </Steps>
                            {dialog}
                        </>
                    )
                const move = (from: number, to: number) => {
                    const ids = list.map((one) => one.id)
                    ids.splice(to, 0, ...ids.splice(from, 1))
                    order.mutate(ids)
                }
                return (
                    <>
                        <Now label={about.label} list={list} />
                        <section aria-labelledby="ai-accounts" className="grid gap-2">
                            <div className="flex items-end justify-between gap-3">
                                <div>
                                    <h3 id="ai-accounts" className="font-semibold">
                                        Accounts
                                    </h3>
                                    <p className="text-ink-faint">
                                        Pilot uses the first that may use the model. When one has no
                                        balance left or rejects its key, it goes on to the next.
                                    </p>
                                </div>
                                <Button variant="outline" onClick={() => setEditing({})}>
                                    Add account
                                </Button>
                            </div>
                            <List label="Accounts">
                                {list.map((one, i) => (
                                    <Row key={one.id}>
                                        <span className="w-4 text-ink-faint">{i + 1}</span>
                                        <RowText title={one.name} about={facts(one)} />
                                        <AccountState account={one} />
                                        <IconAction
                                            label={"Move " + one.name + " up"}
                                            disabled={i === 0 || order.isPending}
                                            onClick={() => move(i, i - 1)}
                                        >
                                            <ArrowUp />
                                        </IconAction>
                                        <IconAction
                                            label={"Move " + one.name + " down"}
                                            disabled={i === list.length - 1 || order.isPending}
                                            onClick={() => move(i, i + 1)}
                                        >
                                            <ArrowDown />
                                        </IconAction>
                                        <IconAction
                                            label={"Check the key of " + one.name}
                                            disabled={check.isPending}
                                            onClick={() => check.mutate(one.id)}
                                        >
                                            <RefreshCw />
                                        </IconAction>
                                        <IconAction
                                            label={"Change " + one.name}
                                            onClick={() => setEditing({ account: one })}
                                        >
                                            <Pencil />
                                        </IconAction>
                                        <IconAction
                                            label={"Remove " + one.name}
                                            danger
                                            disabled={remove.isPending}
                                            onClick={() =>
                                                confirm(
                                                    {
                                                        title:
                                                            "Remove the account " + one.name + "?",
                                                        about: "Its key is deleted. What it used stays in the usage.",
                                                        action: "Remove",
                                                        danger: true,
                                                    },
                                                    () => remove.mutate(one.id),
                                                )
                                            }
                                        >
                                            <Trash2 />
                                        </IconAction>
                                    </Row>
                                ))}
                            </List>
                            {check.isSuccess && <p role="status">The key works.</p>}
                            <ErrorText error={order.error ?? check.error ?? remove.error} />
                        </section>
                        <AppLink
                            className="block text-primary-text"
                            href="/settings/pilot?view=models"
                        >
                            Which models Pilot uses is in Pilot settings →
                        </AppLink>
                        {dialog}
                    </>
                )
            }}
        </Listed>
    )
}
