import type { SaveCycleInput } from "@kam/api"
import { Button, Input } from "@kam/ui"
import { useId, useState } from "react"
import { footer, form, label } from "./styles"
import type { Kind, Plan, Save } from "./words"

/** A new cycle or module, or one to rename; a cycle has its start and end dates. */
export function PlanForm({
    kind,
    plan,
    busy,
    save,
    close,
}: {
    kind: Kind
    plan?: Plan
    busy: boolean
    save: (change: Save) => void
    close: () => void
}) {
    const [start, setStart] = useState(plan?.startsOn ?? "")
    const id = useId()
    return (
        <form
            className={form}
            onSubmit={(event) => {
                event.preventDefault()
                const fields = new FormData(event.currentTarget)
                const text = (name: string) => String(fields.get(name))
                const body: SaveCycleInput =
                    kind === "cycle"
                        ? {
                              name: text("name"),
                              startDate: text("startDate"),
                              endDate: text("endDate"),
                          }
                        : ({ name: text("name") } as SaveCycleInput)
                save({ save: body, id: plan?.id })
            }}
        >
            <label className={label} htmlFor={id + "name"}>
                Name
                <Input
                    id={id + "name"}
                    name="name"
                    required
                    maxLength={120}
                    autoFocus
                    defaultValue={plan?.name}
                />
            </label>
            {kind === "cycle" && (
                <div className="grid grid-cols-2 gap-3">
                    <label className={label} htmlFor={id + "start"}>
                        Start date
                        <Input
                            id={id + "start"}
                            type="date"
                            name="startDate"
                            required
                            value={start}
                            onChange={(event) => setStart(event.target.value)}
                        />
                    </label>
                    <label className={label} htmlFor={id + "end"}>
                        End date
                        <Input
                            id={id + "end"}
                            type="date"
                            name="endDate"
                            required
                            min={start}
                            defaultValue={plan?.endsOn}
                        />
                    </label>
                </div>
            )}
            <footer className={footer}>
                <Button type="button" variant="outline" onClick={close}>
                    Cancel
                </Button>
                <Button type="submit" disabled={busy}>
                    {plan ? "Save" : "Create " + kind}
                </Button>
            </footer>
        </form>
    )
}
