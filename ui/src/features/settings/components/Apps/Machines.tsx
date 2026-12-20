import { useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { Badge, Button } from "@kam/ui"
import { Plus } from "@kam/ui/icons"
import { listMachinesOptions } from "../../../../shared/api/hooks/settings"
import { dayOnly } from "../../../../shared/lib/dates"
import { Popup } from "../Kit/Dialog"
import { Advanced, Notes, Section, Steps } from "../Kit/Layout"
import { Aside, List, Listed, RowButton, RowText } from "../Kit/Lists"
import { EditMachine } from "./EditMachine"
import { expired, lastDay, summary, type Machine } from "./MachineFields"
import { NewMachine } from "./NewMachine"
import { productName } from "../../../../shared/lib/product"

/** Accounts for scripts and other systems: how many there are, how to add one, and the list. */
export function Machines() {
    const machines = useQuery(listMachinesOptions())
    const [open, setOpen] = useState<string | null>(null)
    const close = () => setOpen(null)
    const list = machines.data ?? []
    return (
        <Section
            title="Machine accounts"
            about="Accounts for integrations, each with its own name, permissions and one API key."
            action={
                <Button onClick={() => setOpen("new")}>
                    <Plus size={15} /> Add machine account
                </Button>
            }
        >
            {machines.data && !list.length && (
                <Steps
                    label="Set up a machine account"
                    steps={[
                        {
                            title: "Add a machine account",
                            about: "Give it a name and tick what it may do.",
                        },
                        {
                            title: "Copy its key into the script",
                            about: `${productName} shows the key only once.`,
                        },
                    ]}
                />
            )}
            <Listed list={machines} empty={!list.length && "No machine accounts yet."}>
                {() => (
                    <List label="Machine accounts">
                        {list.map((one) => (
                            <RowButton key={one.id} onClick={() => setOpen(one.id)}>
                                <RowText title={one.name} about={summary(one.permissions)} />
                                {!one.keyId && <Badge variant="outline">No key</Badge>}
                                {expired(one) && <Badge variant="destructive">Key expired</Badge>}
                                <Aside>
                                    {one.expiresAt
                                        ? "Works until " + dayOnly(lastDay(one))
                                        : "Never expires"}
                                </Aside>
                                <Aside>
                                    {one.lastUsedAt
                                        ? "Used " + dayOnly(one.lastUsedAt)
                                        : "Not used"}
                                </Aside>
                            </RowButton>
                        ))}
                    </List>
                )}
            </Listed>
            <Advanced title="About machine accounts">
                <Notes
                    rows={[
                        [
                            "For",
                            `Scripts and other systems that use the ${productName} API on their own, such as a deploy or a sync.`,
                        ],
                        ["Acts as", "Itself. What it does shows its own name and a Machine badge."],
                        [
                            "Sign-in",
                            "With one API key that you copy into the script. New key stops the old one at once.",
                        ],
                        [
                            "May do",
                            "What you tick, in every project, and never more than you can do yourself.",
                        ],
                        [
                            "Ends",
                            "When its key expires or is removed, or when you remove the account. It stays when the person who added it leaves.",
                        ],
                        [
                            "Not for",
                            "Tools that should act as a person (Linked apps), or someone to talk to (Bots).",
                        ],
                    ]}
                />
            </Advanced>
            <Popup<Machine | "new">
                wide
                value={open === "new" ? "new" : list.find((one) => one.id === open)}
                onClose={close}
            >
                {(one) =>
                    one === "new" ? (
                        <NewMachine onClose={close} />
                    ) : (
                        <EditMachine key={one.id} machine={one} onClose={close} />
                    )
                }
            </Popup>
        </Section>
    )
}
