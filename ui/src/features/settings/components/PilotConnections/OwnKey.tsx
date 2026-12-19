import type { Connection } from "@kam/api"
import { useState } from "react"
import { Button } from "@kam/ui"
import { startConnectionOptions } from "../../../../shared/api/hooks/pilot"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { usePilotConnectionSave } from "../../hooks/usePilotConnectionSave"
import { KeyFields } from "./KeyFields"
import { readOnlyKey } from "./signIns"

/** Someone's own key for a service. */
export function OwnKey({
    one,
}: {
    one: { id: string; name: string; ownForm: Connection["ownForm"] }
}) {
    const save = usePilotConnectionSave(startConnectionOptions())
    const [values, setValues] = useState<string[]>([])
    return (
        <form
            className="grid w-full gap-3"
            aria-label={"Your key for " + one.name}
            onSubmit={(event) => {
                event.preventDefault()
                save.mutate({ connection: one.id, body: { values } })
            }}
        >
            <KeyFields
                way={one.ownForm.way || "bearer"}
                headers={one.ownForm.headers}
                values={values}
                change={setValues}
            />
            <small className="text-xs text-muted">{readOnlyKey}</small>
            <ErrorText error={save.error} />
            <Button type="submit" className="justify-self-start" disabled={save.isPending}>
                Save key
            </Button>
        </form>
    )
}
