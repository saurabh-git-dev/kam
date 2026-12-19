import { Button } from "@kam/ui"
import { X } from "@kam/ui/icons"
import { ways, type Way } from "./signIns"
import { IconAction } from "../../SettingsParts"

// The fields for a key, an app or headers, the same for an admin and for a person with a key of their own.

export type Row = { name: string; value: string }

/** Headers with their values, as many as the service wants. */
export function HeaderRows({
    rows,
    change,
    names,
}: {
    rows: Row[]
    change: (rows: Row[]) => void
    names?: boolean
}) {
    const set = (at: number, next: Partial<Row>) =>
        change(rows.map((row, i) => (i === at ? { ...row, ...next } : row)))
    return (
        <div className="grid gap-2">
            {rows.map((row, i) => (
                <div key={i} className="flex items-center gap-2">
                    <input
                        aria-label={"Name of header " + (i + 1)}
                        placeholder="X-API-Key"
                        required
                        maxLength={60}
                        value={row.name}
                        onChange={(event) => set(i, { name: event.target.value })}
                    />
                    {!names && (
                        <input
                            aria-label={"Value of header " + (i + 1)}
                            placeholder="Value"
                            type="password"
                            autoComplete="off"
                            required
                            maxLength={4000}
                            value={row.value}
                            onChange={(event) => set(i, { value: event.target.value })}
                        />
                    )}
                    <IconAction
                        type="button"
                        variant="ghost"
                        label={"Remove header " + (i + 1)}
                        className="mt-1"
                        onClick={() => change(rows.filter((_, at) => at !== i))}
                    >
                        <X />
                    </IconAction>
                </div>
            ))}
            {rows.length < 10 && (
                <Button
                    type="button"
                    variant="outline"
                    className="justify-self-start"
                    onClick={() => change([...rows, { name: "", value: "" }])}
                >
                    Add header
                </Button>
            )}
        </div>
    )
}

/** The fields of a key: one, a user name and password, or one per header. */
export function KeyFields({
    way,
    headers,
    values,
    change,
}: {
    way: Way
    headers: string[]
    values: string[]
    change: (values: string[]) => void
}) {
    const labels = { bearer: ["Key"], basic: ["User name", "Password or token"], headers }[way]
    return labels.map((label, i) => (
        <label key={label}>
            {label}
            <input
                type={way === "basic" && !i ? "text" : "password"}
                autoComplete="off"
                required
                maxLength={4000}
                value={values[i] ?? ""}
                onChange={(event) =>
                    change(
                        labels.map((_, at) => (at === i ? event.target.value : (values[at] ?? ""))),
                    )
                }
            />
        </label>
    ))
}

const wayAbout: Record<Way, string> = {
    bearer: "Sent as “Authorization: Bearer …”. Most services want this.",
    basic: "Sent as “Authorization: Basic …”. The password is often an API token.",
    headers: "For services that name their own headers, such as X-API-Key. There can be several.",
}

export function WaySelect({ way, change }: { way: Way; change: (way: Way) => void }) {
    return (
        <label>
            Kind of key
            <select value={way} onChange={(event) => change(event.target.value as Way)}>
                {Object.entries(ways).map(([id, label]) => (
                    <option key={id} value={id}>
                        {label}
                    </option>
                ))}
            </select>
            <small className="text-xs text-muted">{wayAbout[way]}</small>
        </label>
    )
}

export function AppFields({ required = false }: { required?: boolean }) {
    return (
        <>
            <label>
                Client ID
                <input name="clientId" autoComplete="off" required={required} maxLength={500} />
            </label>
            <label>
                Client secret
                <input
                    name="clientSecret"
                    type="password"
                    autoComplete="off"
                    required={required}
                    maxLength={1000}
                />
                {!required && (
                    <small className="text-xs text-muted">
                        Leave this empty if the service gave you none.
                    </small>
                )}
            </label>
        </>
    )
}
