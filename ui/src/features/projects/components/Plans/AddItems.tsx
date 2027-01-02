import { Button, Input, NativeSelect, NativeSelectOption, DialogBody, DialogFooter } from "@kam/ui"
import { useState } from "react"
import type { Item } from "../../../items/boardDisplay"
import { form, label } from "./styles"
import { count, maxItems, type Kind, type Plan, type Save } from "./words"

export function AddItems({
    kind,
    plan,
    cycles,
    items,
    projectKey,
    busy,
    save,
}: {
    kind: Kind
    plan: Plan
    cycles: Plan[]
    items: Item[]
    projectKey: string
    busy: boolean
    save: (change: Save) => void
}) {
    const [source, setSource] = useState("")
    const [query, setQuery] = useState("")
    const [chosen, setChosen] = useState<string[]>([])
    const available = items.filter((item) =>
        kind === "cycle" ? (item.cycleId ?? "") === source : !item.moduleId,
    )
    const found = available.filter((item) =>
        (projectKey + "-" + item.number + " " + item.title)
            .toLowerCase()
            .includes(query.trim().toLowerCase()),
    )
    return (
        <form
            className={form}
            onSubmit={(event) => {
                event.preventDefault()
                save(
                    kind === "cycle"
                        ? {
                              cycleItems: {
                                  itemIds: chosen,
                                  sourceId: source || null,
                                  destinationId: plan.id,
                              },
                          }
                        : { moduleItems: { itemIds: chosen, linked: true }, id: plan.id },
                )
            }}
        >
            <DialogBody>
                {cycles.length > 1 && (
                    <label className={label}>
                        From
                        <NativeSelect
                            value={source}
                            onChange={(event) => {
                                setSource(event.target.value)
                                setChosen([])
                            }}
                        >
                            <NativeSelectOption value="">Items without a cycle</NativeSelectOption>
                            {cycles
                                .filter((cycle) => cycle.id !== plan.id)
                                .map((cycle) => (
                                    <NativeSelectOption key={cycle.id} value={cycle.id}>
                                        {cycle.name}
                                    </NativeSelectOption>
                                ))}
                        </NativeSelect>
                    </label>
                )}
                <Input
                    type="search"
                    aria-label="Search open items"
                    placeholder="Search open items"
                    value={query}
                    onChange={(event) => setQuery(event.target.value)}
                />
                <ul
                    className="max-h-[min(320px,45dvh)] overflow-auto rounded-lg border border-line"
                    aria-label="Open items"
                >
                    {found.map((item) => (
                        <li key={item.id}>
                            <label className="flex cursor-pointer items-baseline gap-2.25 px-3 py-2 text-[13px] hover:bg-soft">
                                <input
                                    type="checkbox"
                                    className="w-auto"
                                    checked={chosen.includes(item.id)}
                                    disabled={
                                        busy ||
                                        (chosen.length >= maxItems && !chosen.includes(item.id))
                                    }
                                    onChange={(event) =>
                                        setChosen(
                                            event.target.checked
                                                ? [...chosen, item.id]
                                                : chosen.filter((id) => id !== item.id),
                                        )
                                    }
                                />
                                <small className="flex-none text-xs text-muted">
                                    {projectKey}-{item.number}
                                </small>
                                <span>{item.title}</span>
                            </label>
                        </li>
                    ))}
                    {!found.length && (
                        <li className="p-3 text-muted">
                            {available.length ? "No items match." : "No open items to add."}
                        </li>
                    )}
                </ul>
            </DialogBody>
            <DialogFooter>
                <Button type="submit" disabled={busy || !chosen.length}>
                    {chosen.length ? "Add " + count(chosen.length, "item") : "Add items"}
                </Button>
            </DialogFooter>
        </form>
    )
}
