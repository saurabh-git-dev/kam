import type { Webhook } from "@kam/api"
import { useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { Badge, Button } from "@kam/ui"
import { Plus } from "@kam/ui/icons"
import { listWebhooksOptions } from "../../../../shared/api/hooks/webhooks"
import { Popup } from "../Kit/Dialog"
import { Advanced, Notes, Section, Steps, Summary } from "../Kit/Layout"
import { Aside, List, Listed, RowButton, RowText } from "../Kit/Lists"
import { AddWebhook } from "./AddWebhook"
import { EditWebhook } from "./EditWebhook"
import { OtherWebhook } from "./OtherWebhook"
import type { Made } from "./WebhookFields"
import { productName } from "../../../../shared/lib/product"

const failing = (one: Webhook) => one.enabled && !!one.failingSince

/** Addresses that kam calls when work changes: how they are doing, how to add one, and the list. */
export function Webhooks() {
    const list = useQuery(listWebhooksOptions())
    const [open, setOpen] = useState<string | null>(null)
    const [adding, setAdding] = useState(false)
    const [made, setMade] = useState<Made>()
    const rows = list.data ?? []
    const failingCount = rows.filter(failing).length
    return (
        <Section
            title="Webhooks"
            about={`${productName} calls a web address when work changes.`}
            action={
                <Button onClick={() => setAdding(true)}>
                    <Plus size={15} /> Add webhook
                </Button>
            }
        >
            {list.data && (
                <Summary
                    facts={[
                        {
                            label: "In use",
                            value: rows.filter((one) => one.enabled).length,
                            tone: rows.some((one) => one.enabled) ? "good" : "off",
                        },
                        {
                            label: "Not arriving",
                            value: failingCount,
                            tone: failingCount ? "bad" : undefined,
                        },
                        { label: "Off", value: rows.filter((one) => !one.enabled).length },
                    ]}
                />
            )}
            {list.data && !rows.length && (
                <Steps
                    label="Set up a webhook"
                    steps={[
                        {
                            title: "Copy the address from the other tool",
                            about: "Zapier, n8n, Make, or a script of your own.",
                        },
                        {
                            title: "Add a webhook with that address",
                            about: "Choose what calls it and which projects it sees.",
                        },
                        {
                            title: "Give the signing secret to the other tool",
                            about: `${productName} shows it only once. Then send a test.`,
                        },
                    ]}
                />
            )}
            <Listed list={list} empty={!rows.length && "No webhooks yet."}>
                {() => (
                    <List label="Webhooks">
                        {rows.map((one) => (
                            <RowButton key={one.id} onClick={() => setOpen(one.id)}>
                                <RowText title={one.name} about={one.url} />
                                {failing(one) && <Badge variant="destructive">Not arriving</Badge>}
                                {!one.enabled && (
                                    <Badge variant={one.stopped ? "destructive" : "outline"}>
                                        {one.stopped ? `Turned off by ${productName}` : "Off"}
                                    </Badge>
                                )}
                                {!one.mine && <Aside>{one.owner}</Aside>}
                            </RowButton>
                        ))}
                    </List>
                )}
            </Listed>
            <Advanced title="About webhooks">
                <Notes
                    rows={[
                        [
                            "For",
                            "Zapier, n8n, Make, or a script of your own that should react to changes.",
                        ],
                        [
                            "Can see",
                            "Only projects that the person who added it can open. When they lose a project, it stops there.",
                        ],
                        [
                            "Sends",
                            "The item, what changed and who did it. The words of comments only if you allow it.",
                        ],
                        [
                            "Checks",
                            `Every message is signed the Standard Webhooks way. Use the signing secret to check that it came from ${productName}.`,
                        ],
                        [
                            "Not for",
                            `Changing things in ${productName}. Scripts do that with a Machine account.`,
                        ],
                    ]}
                />
            </Advanced>
            <Popup value={adding} onClose={() => setAdding(false)}>
                {() => (
                    <AddWebhook
                        onClose={() => setAdding(false)}
                        onMade={(one) => {
                            setAdding(false)
                            setMade(one)
                            setOpen(one.id)
                        }}
                    />
                )}
            </Popup>
            <Popup
                wide
                value={rows.find((one) => one.id === open)}
                onClose={() => {
                    setOpen(null)
                    setMade(undefined)
                }}
            >
                {(one) =>
                    one.mine ? (
                        <EditWebhook
                            one={one}
                            made={made}
                            onMade={setMade}
                            onGone={() => setOpen(null)}
                        />
                    ) : (
                        <OtherWebhook one={one} onGone={() => setOpen(null)} />
                    )
                }
            </Popup>
        </Section>
    )
}
