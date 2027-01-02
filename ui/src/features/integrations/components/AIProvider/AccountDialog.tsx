import type { Account, Model } from "@kam/api"
import { useState } from "react"
import { Button, DialogBody, DialogFooter, DialogHeader, DialogTitle } from "@kam/ui"
import { addAccountOptions, changeAccountOptions } from "../../../../shared/api/hooks/ai"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { productName } from "../../../../shared/lib/product"
import { usePilotSettingsSave } from "../../../settings/hooks/usePilotSettingsSave"
import { Fields, Popup, SwitchRow } from "../../../settings/SettingsParts"
import { Switches } from "../../../settings/components/Kit/Lists"
import type { AIProviderPage } from "../../../settings/components/PilotSettings/providers"

type Editing = { account?: Account }

export function AccountDialog({
    about,
    value,
    models,
    onClose,
}: {
    about: AIProviderPage
    value: Editing | null
    models: Model[]
    onClose: () => void
}) {
    return (
        <Popup value={value} onClose={onClose}>
            {({ account }) => (
                <AccountForm about={about} account={account} models={models} onDone={onClose} />
            )}
        </Popup>
    )
}

function AccountForm({
    about,
    account,
    models,
    onDone,
}: {
    about: AIProviderPage
    account?: Account
    models: Model[]
    onDone: () => void
}) {
    const [name, setName] = useState(account?.name ?? "")
    const [key, setKey] = useState("")
    const [allModels, setAllModels] = useState(account?.allModels ?? true)
    const [chosen, setChosen] = useState(new Set(account?.models ?? []))
    const [enabled, setEnabled] = useState(account?.enabled ?? true)
    const add = usePilotSettingsSave(addAccountOptions(about.id), onDone)
    const change = usePilotSettingsSave(changeAccountOptions(about.id), onDone)
    const saving = add.isPending || change.isPending
    const toggle = (id: string, on: boolean) => {
        const next = new Set(chosen)
        if (on) next.add(id)
        else next.delete(id)
        setChosen(next)
    }
    return (
        <form
            onSubmit={(event) => {
                event.preventDefault()
                const body = {
                    name: name.trim(),
                    key: key.trim() || undefined,
                    allModels,
                    models: allModels ? [] : [...chosen],
                    enabled,
                }
                if (account) change.mutate({ account: account.id, body })
                else add.mutate(body)
            }}
            className="contents"
        >
            <DialogHeader>
                <DialogTitle>
                    {account ? "Change " + account.name : "Add an account of " + about.label}
                </DialogTitle>
            </DialogHeader>
            <DialogBody className="gap-3">
                <Fields>
                    <label>
                        Name
                        <input
                            required
                            maxLength={40}
                            value={name}
                            placeholder="Team"
                            onChange={(event) => setName(event.target.value)}
                        />
                    </label>
                    <label>
                        API key
                        <input
                            type="password"
                            autoComplete="off"
                            required={!account}
                            minLength={20}
                            maxLength={300}
                            value={key}
                            placeholder={
                                account ? "Saved, ends in " + account.keyHint : about.placeholder
                            }
                            onChange={(event) => setKey(event.target.value)}
                        />
                        <small>
                            {account ? "Leave it empty to keep the saved key. " : about.keys + " "}
                            {productName} checks it, stores it encrypted and never shows it again.
                        </small>
                    </label>
                    <Switches>
                        <SwitchRow
                            name="On"
                            about="Pilot uses this account."
                            checked={enabled}
                            onChange={setEnabled}
                        />
                        <SwitchRow
                            name="Every model"
                            about="Also the models added to the registry later."
                            checked={allModels}
                            onChange={setAllModels}
                        />
                    </Switches>
                    {!allModels && (
                        <fieldset>
                            <legend>Models it may use</legend>
                            {models.length === 0 ? (
                                <p className="text-ink-faint">
                                    The registry of {about.label} has no models.
                                </p>
                            ) : (
                                <Switches>
                                    {models.map((one) => (
                                        <SwitchRow
                                            key={one.id}
                                            name={one.name || one.model}
                                            about={
                                                one.enabled
                                                    ? one.model
                                                    : one.model + " · off in the registry"
                                            }
                                            checked={chosen.has(one.id)}
                                            onChange={(on) => toggle(one.id, on)}
                                        />
                                    ))}
                                </Switches>
                            )}
                        </fieldset>
                    )}
                </Fields>
                <ErrorText error={add.error ?? change.error} />
            </DialogBody>
            <DialogFooter>
                <Button type="button" variant="outline" onClick={onDone}>
                    Cancel
                </Button>
                <Button type="submit" disabled={saving}>
                    {saving ? "Checking the key…" : account ? "Save" : "Add account"}
                </Button>
            </DialogFooter>
        </form>
    )
}
