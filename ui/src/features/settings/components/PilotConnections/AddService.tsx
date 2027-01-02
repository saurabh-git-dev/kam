import type { Connection, ConnectionInput } from "@kam/api"
import { useState } from "react"
import {
    Button,
    DialogBody,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    Input,
} from "@kam/ui"
import { Info } from "@kam/ui/icons"
import type { ReactNode } from "react"
import { addConnectionOptions, pilotSettingsKeys } from "../../../../shared/api/hooks/pilot"
import { useAction } from "../../../../shared/api/useAction"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { Advanced, CopyField } from "../../SettingsParts"
import { AppFields, HeaderRows, KeyFields, WaySelect, type Row } from "./KeyFields"
import { SignInCards } from "./SignInCards"
import { readOnlyKey, type Way } from "./signIns"
import { productName } from "../../../../shared/lib/product"

/** One group of the Advanced fold, under a small heading. */
const Group = ({ title, children }: { title: string; children: ReactNode }) => (
    <section className="grid gap-3 not-first:border-t not-first:pt-4">
        <h3 className="text-sm font-semibold text-ink">{title}</h3>
        {children}
    </section>
)

export function AddService({
    callback,
    onDone,
    onCancel,
}: {
    callback: string
    onDone: (id: string) => void
    onCancel: () => void
}) {
    const [signIn, setSignIn] = useState<Connection["signIn"]>("personal")
    const [way, setWay] = useState<Way>("bearer")
    const [values, setValues] = useState<string[]>([])
    const [rows, setRows] = useState<Row[]>([{ name: "", value: "" }])
    const [extra, setExtra] = useState<Row[]>([])
    const add = useAction(addConnectionOptions(), [pilotSettingsKeys.connections], ({ id }) =>
        onDone(id),
    )
    const own = way === "headers"
    const keyed = signIn === "key" || signIn === "own_key"
    return (
        <form
            className="contents"
            onSubmit={(event) => {
                event.preventDefault()
                add.mutate({
                    ...Object.fromEntries(new FormData(event.currentTarget)),
                    way,
                    names: own ? rows.map((row) => row.name) : [],
                    values: signIn === "key" ? (own ? rows.map((row) => row.value) : values) : [],
                    headers: signIn === "key" ? [] : extra,
                } as ConnectionInput)
            }}
        >
            <DialogHeader>
                <DialogTitle>Add a service</DialogTitle>
                <DialogDescription>
                    Connect an MCP server so Pilot can use its tools.
                </DialogDescription>
            </DialogHeader>
            <DialogBody>
                <div className="grid gap-4 sm:grid-cols-2 sm:items-start">
                    <label>
                        Name
                        <Input
                            name="name"
                            required
                            maxLength={40}
                            placeholder="Error tracker"
                            autoFocus
                        />
                    </label>
                    <label>
                        MCP address
                        <Input
                            name="url"
                            type="url"
                            required
                            maxLength={1000}
                            placeholder="https://mcp.example.com/mcp"
                        />
                        <small className="mt-1 block">
                            From the service’s docs. It can’t be changed later.
                        </small>
                    </label>
                </div>
                <SignInCards value={signIn} change={setSignIn} />
                {(keyed || signIn === "app") && (
                    <div className="grid gap-4 rounded-lg border border-line bg-sub p-4">
                        {keyed && <WaySelect way={way} change={setWay} />}
                        {signIn === "key" && !own && (
                            <KeyFields way={way} headers={[]} values={values} change={setValues} />
                        )}
                        {keyed && own && (
                            <HeaderRows rows={rows} change={setRows} names={signIn === "own_key"} />
                        )}
                        {signIn === "key" && <small>{readOnlyKey}</small>}
                        {signIn === "app" && <AppFields required />}
                    </div>
                )}
                {signIn !== "key" && (
                    <Advanced className="" keepMounted>
                        {signIn === "personal" && (
                            <Group title="Registered app">
                                <small>
                                    Most services don’t need one. Otherwise, register {productName}{" "}
                                    there with this return address.
                                </small>
                                <CopyField label="Return address" value={callback} />
                                <AppFields />
                            </Group>
                        )}
                        {(signIn === "personal" || signIn === "app") && (
                            <Group title="Sign-in">
                                <small>
                                    {productName} finds these itself. Fill them in only when it says
                                    it can’t.
                                </small>
                                <label>
                                    Scopes
                                    <Input
                                        name="scopes"
                                        autoComplete="off"
                                        maxLength={1000}
                                        placeholder="read:docs read:issues"
                                    />
                                </label>
                                {signIn === "personal" && (
                                    <label>
                                        Authorization address
                                        <Input name="authorizeUrl" type="url" maxLength={500} />
                                    </label>
                                )}
                                <label>
                                    Token address
                                    <Input name="tokenUrl" type="url" maxLength={500} />
                                </label>
                            </Group>
                        )}
                        <Group title="Headers for every request">
                            <small>Only when the service asks for them next to the sign-in.</small>
                            <HeaderRows rows={extra} change={setExtra} />
                        </Group>
                    </Advanced>
                )}
                <p className="flex items-start gap-2 rounded-lg bg-sub px-3 py-2.5 text-sm text-ink-soft">
                    <Info size={16} className="mt-px shrink-0 text-ink-faint" aria-hidden />
                    Only admins may use it at first. You choose who else after adding it.
                </p>
                <ErrorText error={add.error} />
            </DialogBody>
            <DialogFooter>
                <Button type="button" variant="secondary" onClick={onCancel}>
                    Cancel
                </Button>
                <Button type="submit" disabled={add.isPending}>
                    {add.isPending ? "Adding…" : "Add service"}
                </Button>
            </DialogFooter>
        </form>
    )
}
