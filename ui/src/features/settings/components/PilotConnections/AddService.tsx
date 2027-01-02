import { PickField } from "../../../../shared/components/PickField"
import type { Connection, ConnectionInput } from "@kam/api"
import { useState } from "react"
import { Button, DialogBody, DialogFooter, DialogHeader, DialogTitle } from "@kam/ui"
import { addConnectionOptions, pilotSettingsKeys } from "../../../../shared/api/hooks/pilot"
import { useAction } from "../../../../shared/api/useAction"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { Advanced, CopyField, Step, Steps } from "../../SettingsParts"
import { AppFields, HeaderRows, KeyFields, WaySelect, type Row } from "./KeyFields"
import { readOnlyKey, signIns, type Way } from "./signIns"
import { productName } from "../../../../shared/lib/product"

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
            </DialogHeader>
            <DialogBody className="gap-3">
                <Steps label="Add a service">
                    <Step id="add-service" number={1} title="Name it and give its address">
                        <label>
                            Name
                            <input
                                name="name"
                                required
                                maxLength={40}
                                placeholder="Error tracker"
                                autoFocus
                            />
                        </label>
                        <label>
                            MCP address
                            <input
                                name="url"
                                type="url"
                                required
                                maxLength={1000}
                                placeholder="https://mcp.example.com/mcp"
                            />
                            <small className="text-xs text-ink-faint">
                                From the documentation of the service. It cannot be changed later.
                            </small>
                        </label>
                    </Step>
                    <Step id="add-service" number={2} title="Choose how Pilot signs in">
                        <div className="grid gap-1">
                            Sign-in
                            <PickField
                                label="Sign-in"
                                name="signIn"
                                value={signIn}
                                options={Object.entries(signIns).map(([value, [label]]) => ({
                                    value,
                                    label,
                                }))}
                                onChange={(next) => setSignIn(next as Connection["signIn"])}
                            />
                            <small className="text-xs text-ink-faint">{signIns[signIn][1]}</small>
                        </div>
                        {keyed && <WaySelect way={way} change={setWay} />}
                        {signIn === "key" && !own && (
                            <KeyFields way={way} headers={[]} values={values} change={setValues} />
                        )}
                        {keyed && own && (
                            <HeaderRows rows={rows} change={setRows} names={signIn === "own_key"} />
                        )}
                        {signIn === "key" && (
                            <small className="text-xs text-ink-faint">{readOnlyKey}</small>
                        )}
                        {signIn === "app" && <AppFields required />}
                    </Step>
                    <Step id="add-service" number={3} title="Add it, then choose who may use it">
                        <p className="text-ink-faint">
                            Only admins may use it at first. You choose who else after adding it.
                        </p>
                    </Step>
                </Steps>
                {signIn === "personal" && (
                    <Advanced className="" title="The service wants a registered app" keepMounted>
                        <small className="text-xs text-ink-faint">
                            Most services don't need this. Otherwise, register {productName} there
                            with this return address.
                        </small>
                        <CopyField label="Return address" value={callback} />
                        <AppFields />
                    </Advanced>
                )}
                {signIn !== "key" && (
                    <Advanced className="" title="More options" keepMounted>
                        {(signIn === "personal" || signIn === "app") && (
                            <>
                                <label>
                                    Scopes
                                    <input
                                        name="scopes"
                                        autoComplete="off"
                                        maxLength={1000}
                                        placeholder="read:docs read:issues"
                                    />
                                    <small className="text-xs text-ink-faint">
                                        Leave this empty to use what the service suggests.
                                    </small>
                                </label>
                                <small className="text-xs text-ink-faint">
                                    {productName} finds the sign-in addresses itself. Fill them in
                                    only when it says that it can't.
                                </small>
                                {signIn === "personal" && (
                                    <label>
                                        Authorization address
                                        <input name="authorizeUrl" type="url" maxLength={500} />
                                    </label>
                                )}
                                <label>
                                    Token address
                                    <input name="tokenUrl" type="url" maxLength={500} />
                                </label>
                            </>
                        )}
                        <div className="grid gap-2">
                            <strong>Headers for every request</strong>
                            <small className="text-xs text-ink-faint">
                                Only when the service asks for them next to the sign-in.
                            </small>
                            <HeaderRows rows={extra} change={setExtra} />
                        </div>
                    </Advanced>
                )}
                <ErrorText error={add.error} />
            </DialogBody>
            <DialogFooter>
                <Button type="button" variant="secondary" onClick={onCancel}>
                    Cancel
                </Button>
                <Button type="submit" disabled={add.isPending}>
                    Add
                </Button>
            </DialogFooter>
        </form>
    )
}
