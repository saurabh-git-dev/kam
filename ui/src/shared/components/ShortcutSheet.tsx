import {
    Dialog,
    DialogBody,
    DialogContent,
    DialogDescription,
    DialogHeader,
    DialogTitle,
} from "@kam/ui"
import { useKeyOverrides, keysOf } from "../keyboard/keyMap"
import { shortcutGroups, shortcuts } from "../keyboard/shortcuts"
import { KeyCaps } from "./KeyCaps"
import { PeekOver } from "../lively/PeekOver"

/** The "?" list: every shortcut, by group, with the keys the person has now. */
export function ShortcutSheet({ onDismiss }: { onDismiss: () => void }) {
    useKeyOverrides()
    return (
        <Dialog open onOpenChange={(open) => !open && onDismiss()}>
            <DialogContent size="md" data-keys-shown>
                <PeekOver sheet="[data-keys-shown]" />
                <DialogHeader>
                    <DialogTitle>Keyboard shortcuts</DialogTitle>
                    <DialogDescription>
                        Change them in your settings, under Keyboard.
                    </DialogDescription>
                </DialogHeader>
                <DialogBody className="grid gap-5 sm:grid-cols-2">
                    {shortcutGroups().map((group) => (
                        <section key={group} className="grid content-start gap-2">
                            <h3 className="text-sm font-semibold">{group}</h3>
                            <dl className="grid gap-1.5">
                                {shortcuts
                                    .filter((one) => one.group === group)
                                    .map((one) => (
                                        <div
                                            key={one.id}
                                            className="flex items-center justify-between gap-3 text-sm"
                                        >
                                            <dt className="truncate" title={one.label}>
                                                {one.label}
                                            </dt>
                                            <dd>
                                                <KeyCaps keys={keysOf(one.id)} />
                                            </dd>
                                        </div>
                                    ))}
                            </dl>
                        </section>
                    ))}
                </DialogBody>
            </DialogContent>
        </Dialog>
    )
}
