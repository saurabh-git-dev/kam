import { Button, DialogBody, DialogFooter } from "@kam/ui"
import { useState } from "react"
import { PickField } from "../../../../shared/components/PickField"
import type { Item } from "../../../items/boardDisplay"
import { form, label } from "./styles"
import { count, maxItems, type Plan, type Save } from "./words"

export function MoveItems({
    plan,
    items,
    others,
    busy,
    save,
    close,
}: {
    plan: Plan
    items: Item[]
    others: Plan[]
    busy: boolean
    save: (change: Save) => void
    close: () => void
}) {
    const batch = items.slice(0, maxItems)
    const [to, setTo] = useState(others[0]?.id ?? "")
    return (
        <form
            className={form}
            onSubmit={(event) => {
                event.preventDefault()
                save({
                    cycleItems: {
                        itemIds: batch.map((item) => item.id),
                        sourceId: plan.id,
                        destinationId: to || null,
                    },
                })
            }}
        >
            <DialogBody>
                <p>
                    {count(batch.length, "open item")} will leave {plan.name}. Finished items stay.
                </p>
                <div className={label}>
                    Move to
                    <PickField
                        label="Move to"
                        value={to}
                        options={[
                            ...others.map((cycle) => ({ value: cycle.id, label: cycle.name })),
                            { value: "", label: "No cycle" },
                        ]}
                        onChange={setTo}
                    />
                </div>
            </DialogBody>
            <DialogFooter>
                <Button type="button" variant="outline" onClick={close}>
                    Cancel
                </Button>
                <Button type="submit" disabled={busy || !batch.length}>
                    Move {count(batch.length, "item")}
                </Button>
            </DialogFooter>
        </form>
    )
}
