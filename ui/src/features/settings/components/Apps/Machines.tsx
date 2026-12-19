import { useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { Badge, Button } from "@kam/ui"
import { Plus } from "@kam/ui/icons"
import { listMachinesOptions } from "../../../../shared/api/hooks/settings"
import { dayOnly } from "../../../../shared/lib/dates"
import { roleName, useRoles } from "../../hooks/useSettings"
import { Popup } from "../Kit/Dialog"
import { Advanced, Notes, Section, Steps, Summary } from "../Kit/Layout"
import { Aside, List, Listed, RowButton, RowText } from "../Kit/Lists"
import { EditMachine } from "./EditMachine"
import type { Machine } from "./MachineFields"
import { NewMachine } from "./NewMachine"
import { productName } from "../../../../shared/lib/product"

const ended = (machine: Machine) => !!machine.endsAt && new Date(machine.endsAt) < new Date()

/** Accounts for scripts and other systems: how many there are, how to add one, and the list. */
export function Machines() {
    const roles = useRoles()
    const machines = useQuery(listMachinesOptions())
    const [open, setOpen] = useState<string | null>(null)
    const close = () => setOpen(null)
    const list = machines.data ?? []
    return (
        <Section
            title="Machine accounts"
            about="Accounts for integrations, with their own name and role."
            action={
                <Button onClick={() => setOpen("new")}>
                    <Plus size={15} /> Add machine account
                </Button>
            }
        >
            {machines.data && (
                <Summary
                    facts={[
                        { label: "Machine accounts", value: list.length },
                        {
                            label: "Ended",
                            value: list.filter(ended).length,
                            tone: list.some(ended) ? "off" : undefined,
                        },
                        {
                            label: "Never used",
                            value: list.filter((one) => !one.usedAt).length,
                        },
                    ]}
                />
            )}
            {machines.data && !list.length && (
                <Steps
                    label="Set up a machine account"
                    steps={[
                        {
                            title: "Add a machine account",
                            about: "Give it a name, a role and what it may do.",
                        },
                        {
                            title: "Copy its client ID and secret into the script",
                            about: `${productName} shows the secret only once.`,
                        },
                        {
                            title: "Add it to projects under Members",
                            about: "Not needed for a role that opens every project.",
                        },
                    ]}
                />
            )}
            <Listed list={machines} empty={!list.length && "No machine accounts yet."}>
                {() => (
                    <List label="Machine accounts">
                        {list.map((one) => (
                            <RowButton key={one.id} onClick={() => setOpen(one.id)}>
                                <RowText title={one.name} about={one.id} />
                                {ended(one) && <Badge variant="destructive">Ended</Badge>}
                                <Aside>{roleName(roles.data, one.role) || "No access"}</Aside>
                                <Aside>
                                    {one.usedAt ? "Used " + dayOnly(one.usedAt) : "Not used"}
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
                        ["Sign-in", "With a client ID and a secret that you copy into the script."],
                        [
                            "Ends",
                            "On its last day, or when you remove it. It stays when the person who added it leaves.",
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
