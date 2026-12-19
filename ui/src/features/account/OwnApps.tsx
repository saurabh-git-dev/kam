import type { OwnApp, OwnAppsAnswer, SaveOwnAppInput } from "@kam/api"
import { useState, type FormEvent } from "react"
import { useQuery } from "@tanstack/react-query"
import { Button, DialogDescription, DialogTitle } from "@kam/ui"
import { Plus } from "@kam/ui/icons"
import {
    authKeys,
    newOwnSecretOptions,
    ownAppsOptions,
    removeOwnAppOptions,
    saveOwnAppOptions,
} from "../../shared/api/hooks/auth"
import { AppSecrets, Credentials, type Made } from "../settings/AppCredentials"
import { allRights, RightsPicker, rightsText } from "../settings/AppRights"
import {
    day,
    Fields,
    fieldsOf,
    List,
    Popup,
    RowButton,
    RowText,
    SwitchRow,
} from "../settings/SettingsParts"
import { useAction } from "../../shared/api/useAction"
import { confirm } from "../../shared/lib/confirm"
import { ErrorText } from "../../shared/components/ErrorText"
import { productName } from "../../shared/lib/product"

type Own = OwnAppsAnswer

export const useOwnApps = () => useQuery(ownAppsOptions())

// A change to someone's own apps also changes what they have connected.
const changed = [authKeys.ownApps(), authKeys.connectedApps()]

// Apps that someone adds with an ID and a secret. Only they can sign in with them.
export function OwnApps({ own }: { own: Own }) {
    const [open, setOpen] = useState<OwnApp | "new" | null>(null)
    if (own.problem && !own.apps.length) return null
    return (
        <section aria-labelledby="own-apps-title">
            <div className="flex flex-wrap items-start justify-between gap-x-4 gap-y-2">
                <div className="min-w-60 flex-1">
                    <h2 id="own-apps-title" className="text-base font-semibold">
                        Your own apps
                    </h2>
                    <p className="mt-1 text-muted">
                        For a program of your own that uses the {productName} API. It gets an ID,
                        and a secret if it runs on a server. Only you can sign in with it.
                    </p>
                </div>
                {!own.problem && (
                    <Button variant="outline" onClick={() => setOpen("new")}>
                        <Plus /> Add app
                    </Button>
                )}
            </div>
            {own.problem && (
                <p role="status" className="mt-4 rounded-lg border bg-panel px-4 py-3 text-muted">
                    {own.problem} These apps do not work now.
                </p>
            )}
            {own.apps.length > 0 && (
                <div className="mt-4">
                    <List label="Your own apps">
                        {own.apps.map((app) => (
                            <RowButton key={app.id} onClick={() => setOpen(app)}>
                                <RowText title={app.name} about={rightsText(app.rights)} />
                                <small className="max-w-52 flex-none truncate text-xs text-muted">
                                    {app.usedAt ? "Used " + day(app.usedAt) : "Not used"}
                                </small>
                            </RowButton>
                        ))}
                    </List>
                </div>
            )}
            <Popup wide value={open} onClose={() => setOpen(null)}>
                {(app) => (
                    <AppForm
                        app={app === "new" ? undefined : app}
                        own={own}
                        onClose={() => setOpen(null)}
                    />
                )}
            </Popup>
        </section>
    )
}

function AppForm({ app, own, onClose }: { app?: OwnApp; own: Own; onClose: () => void }) {
    const [rights, setRights] = useState(app?.rights ?? ["items.read"])
    const [secret, setSecret] = useState(false)
    const [made, setMade] = useState<Made>()
    const save = useAction(saveOwnAppOptions(), changed, (answer) =>
        answer ? setMade(answer) : onClose(),
    )
    const renew = useAction(newOwnSecretOptions(), changed, setMade)
    const remove = useAction(removeOwnAppOptions(), changed, onClose)
    const busy = save.isPending || renew.isPending || remove.isPending
    const error = save.error ?? renew.error ?? remove.error
    if (made && !app)
        return (
            <>
                <DialogTitle>App added</DialogTitle>
                <Credentials made={made} />
                <footer>
                    <Button onClick={onClose}>Done</Button>
                </footer>
            </>
        )
    const submit = (event: FormEvent<HTMLFormElement>) => {
        const fields = fieldsOf(event)
        const redirects = fields.redirects.split(/\s+/).filter(Boolean)
        save.mutate({
            id: app?.id ?? "",
            name: fields.name,
            redirects,
            rights: rights as SaveOwnAppInput["rights"],
            secret,
        })
    }
    return (
        <>
            <form onSubmit={submit}>
                <DialogTitle>{app?.name ?? "Add an app"}</DialogTitle>
                <DialogDescription className="break-all">
                    {app ? app.id : "It acts as you, and only does what you tick."}
                </DialogDescription>
                <Fields>
                    <label>
                        Name
                        <input
                            name="name"
                            maxLength={120}
                            defaultValue={app?.name}
                            required
                            autoFocus={!app}
                        />
                    </label>
                    <label>
                        Return addresses
                        <textarea
                            name="redirects"
                            rows={2}
                            defaultValue={app?.redirects.join("\n")}
                            placeholder="https://app.example.org/callback"
                            spellCheck={false}
                            required
                        />
                        <small className="font-normal">
                            One per line, exactly as the app uses them. Its documentation calls them
                            redirect or callback URLs.
                        </small>
                    </label>
                    {!app && (
                        <SwitchRow
                            name="Runs on a server"
                            about="It then gets a client secret as well. Leave this off for apps on phones and computers."
                            checked={secret}
                            onChange={setSecret}
                        />
                    )}
                    <div className="grid gap-2">
                        <span className="font-medium">What it may do</span>
                        <RightsPicker
                            wide
                            value={rights}
                            can={allRights}
                            blocked={own.blocked}
                            onChange={setRights}
                        />
                        <small>
                            {app
                                ? "Taking something away counts at once. For something new, sign in again or change it under Connected apps."
                                : "You can choose less when you sign in."}
                        </small>
                    </div>
                </Fields>
                <ErrorText error={error} />
                <footer>
                    <Button type="button" variant="outline" onClick={onClose}>
                        Cancel
                    </Button>
                    <Button type="submit" disabled={busy || !rights.length || !!own.problem}>
                        {app ? "Save" : "Add app"}
                    </Button>
                </footer>
            </form>
            {app && (
                <fieldset>
                    {made && <Credentials made={made} />}
                    <small>
                        Added on {day(app.createdAt)}
                        {app.secrets > 1 && ". Two secrets work now"}.
                    </small>
                    <footer>
                        {app.secrets > 0 && !own.problem && (
                            <AppSecrets
                                name={app.name}
                                disabled={busy}
                                onRenew={(now) => renew.mutate({ id: app.id, now })}
                            />
                        )}
                        <Button
                            variant="outline"
                            disabled={busy}
                            onClick={() =>
                                confirm(
                                    {
                                        title: "Remove " + app.name + "?",
                                        about: "It loses access now.",
                                        action: "Remove",
                                        danger: true,
                                    },
                                    () => remove.mutate({ id: app.id }),
                                )
                            }
                        >
                            Remove
                        </Button>
                    </footer>
                </fieldset>
            )}
        </>
    )
}
