import type { Connection } from "@kam/api"
import { useState } from "react"
import { Button } from "@kam/ui"
import { KeyRound } from "@kam/ui/icons"
import { AppFields, HeaderRows, KeyFields, WaySelect, type Row } from "./KeyFields"
import { signIns, ways, type Way } from "./signIns"

const start = (form: HTMLFormElement | null) =>
    form?.querySelector<HTMLElement>("select, input")?.focus()

/** Replaces a saved key, app or header. What is saved now is never shown. */
export function NewCredentials({
    one,
    busy,
    save,
}: {
    one: Connection
    busy: boolean
    save: (body: object, done: () => void) => void
}) {
    const [open, setOpen] = useState(false)
    // The keyboard goes on where it was before the form opened.
    const [back, setBack] = useState(false)
    const [way, setWay] = useState<Way>("bearer")
    const [values, setValues] = useState<string[]>([])
    const [rows, setRows] = useState<Row[]>([{ name: "", value: "" }])
    const app = one.signIn === "personal" || one.signIn === "app"
    const own = one.signIn !== "key" || way === "headers"
    const about = [
        one.headers.length ? "Saved headers: " + one.headers.join(", ") : "",
        app && one.ownApp ? "A client ID is saved" : "",
        one.ownForm.way ? "Each person enters: " + ways[one.ownForm.way].toLowerCase() : "",
    ].filter(Boolean)
    if (!open)
        return (
            <section className="flex flex-wrap items-center gap-3" aria-label="Sign-in">
                <div className="min-w-48 flex-1">
                    <h3 className="font-semibold">Sign-in</h3>
                    <small className="text-xs text-muted">
                        {about.join(". ") || signIns[one.signIn][1]}
                    </small>
                </div>
                <Button
                    variant="outline"
                    autoFocus={back}
                    onClick={() => {
                        setBack(true)
                        setOpen(true)
                    }}
                >
                    <KeyRound aria-hidden />
                    Change
                </Button>
            </section>
        )
    return (
        <form
            className="grid gap-3"
            ref={start}
            onSubmit={(event) => {
                event.preventDefault()
                const filled = rows.filter((row) => row.name)
                const keyValues = way === "headers" ? rows.map((row) => row.value) : values
                save(
                    {
                        ...Object.fromEntries(new FormData(event.currentTarget)),
                        way,
                        names: way === "headers" ? rows.map((row) => row.name) : [],
                        values: one.signIn === "key" ? keyValues : [],
                        headers: one.signIn === "key" ? [] : filled,
                    },
                    () => setOpen(false),
                )
            }}
        >
            <h3 className="font-semibold">Sign-in</h3>
            {one.signIn === "key" && <WaySelect way={way} change={setWay} />}
            {one.signIn === "key" && !own && (
                <KeyFields way={way} headers={[]} values={values} change={setValues} />
            )}
            {app && (
                <>
                    <small className="text-xs text-muted">
                        Leave the client ID empty to keep the one that is saved.
                    </small>
                    <AppFields />
                    <label>
                        Scopes
                        <input
                            name="scopes"
                            autoComplete="off"
                            maxLength={1000}
                            defaultValue={one.scopes}
                        />
                    </label>
                </>
            )}
            {own && (
                <div className="grid gap-2">
                    <strong>Headers for every request</strong>
                    <small className="text-xs text-muted">
                        These replace all saved headers. Remove every row to keep the saved ones.
                    </small>
                    <HeaderRows rows={rows} change={setRows} />
                </div>
            )}
            <div className="flex gap-2">
                <Button type="submit" disabled={busy}>
                    Save sign-in
                </Button>
                <Button type="button" variant="outline" onClick={() => setOpen(false)}>
                    Cancel
                </Button>
            </div>
        </form>
    )
}
