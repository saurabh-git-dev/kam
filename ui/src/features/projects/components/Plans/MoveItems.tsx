import { Button, NativeSelect, NativeSelectOption, DialogBody, DialogFooter } from "@kam/ui"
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
    return (
        <form
            className={form}
            onSubmit={(event) => {
                event.preventDefault()
                const to = new FormData(event.currentTarget).get("to")
                save({
                    cycleItems: {
                        itemIds: batch.map((item) => item.id),
                        sourceId: plan.id,
                        destinationId: typeof to === "string" && to ? to : null,
                    },
                })
            }}
        >
            <DialogBody>
                <p>
                    {count(batch.length, "open item")} will leave {plan.name}. Finished items stay.
                </p>
                <label className={label}>
                    Move to
                    <NativeSelect name="to">
                        {others.map((cycle) => (
                            <NativeSelectOption key={cycle.id} value={cycle.id}>
                                {cycle.name}
                            </NativeSelectOption>
                        ))}
                        <NativeSelectOption value="">No cycle</NativeSelectOption>
                    </NativeSelect>
                </label>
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
