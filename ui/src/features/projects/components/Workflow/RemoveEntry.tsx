import {
    AlertDialog,
    AlertDialogCancel,
    AlertDialogContent,
    AlertDialogDescription,
    AlertDialogFooter,
    AlertDialogHeader,
    AlertDialogTitle,
    Button,
    NativeSelect,
    NativeSelectOption,
} from "@kam/ui"
import { useId, useState } from "react"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { itemCount } from "./RowName"
import { form } from "./styles"
import type { Entry, Kind } from "./words"

/** What deleting does to the items that use a status or label. */
function whatHappens(kind: Kind, used: number) {
    if (kind === "states" && used > 0)
        return (
            itemCount(used) +
            " will move to another status first. Past changes will show “Deleted status”."
        )
    if (kind === "labels" && used) return "It will be removed from " + itemCount(used) + "."
    return "No items use it."
}

/** Asks before a status or label is deleted, and where the items of a status go. */
export function RemoveEntry({
    kind,
    entry,
    used,
    others,
    busy,
    error,
    remove,
    close,
}: {
    kind: Kind
    entry: Entry
    used: number
    others: Entry[]
    busy: boolean
    error: Error | null
    remove: (moveTo: string) => void
    close: () => void
}) {
    const id = useId()
    const [target, setTarget] = useState(
        (others.find((other) => other.stateGroup === entry.stateGroup) ?? others[0])?.id ?? "",
    )
    const moving = kind === "states" && used > 0
    let action = moving ? "Move and delete" : "Delete"
    if (busy) action = "Deleting…"
    return (
        <AlertDialog open onOpenChange={(open) => !open && !busy && close()}>
            <AlertDialogContent className={form}>
                <AlertDialogHeader>
                    <AlertDialogTitle>Delete “{entry.name}”?</AlertDialogTitle>
                    <AlertDialogDescription>
                        {whatHappens(kind, used)} This can’t be undone.
                    </AlertDialogDescription>
                </AlertDialogHeader>
                {moving && (
                    <div>
                        <label htmlFor={id}>Move items to</label>
                        <NativeSelect
                            id={id}
                            value={target}
                            onChange={(e) => setTarget(e.target.value)}
                            disabled={busy}
                        >
                            {others.map((other) => (
                                <NativeSelectOption key={other.id} value={other.id}>
                                    {other.name}
                                </NativeSelectOption>
                            ))}
                        </NativeSelect>
                    </div>
                )}
                <ErrorText error={error} />
                <AlertDialogFooter>
                    <AlertDialogCancel disabled={busy}>Cancel</AlertDialogCancel>
                    <Button
                        variant="destructive"
                        disabled={busy}
                        onClick={() => remove(moving ? target : "")}
                    >
                        {action}
                    </Button>
                </AlertDialogFooter>
            </AlertDialogContent>
        </AlertDialog>
    )
}
