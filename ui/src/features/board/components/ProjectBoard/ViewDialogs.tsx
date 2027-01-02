import type { View } from "@kam/api"
import {
    Button,
    Dialog,
    DialogBody,
    DialogContent,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    Input,
} from "@kam/ui"
import { useState } from "react"
import { IconPicker } from "../../../../shared/components/IconPicker"
import { useBoard } from "../../hooks/useBoard"

export type ViewDialog = { kind: "saveAs" } | { kind: "rename" | "icon" | "share"; view: View }

function NameDialog({
    title,
    start,
    done,
}: {
    title: string
    start: string
    done: (name: string) => void
}) {
    const [name, setName] = useState(start)
    return (
        <form
            className="contents"
            onSubmit={(event) => {
                event.preventDefault()
                if (name.trim()) done(name.trim())
            }}
        >
            <DialogHeader>
                <DialogTitle>{title}</DialogTitle>
            </DialogHeader>
            <DialogBody>
                <label className="grid gap-1 text-sm">
                    Name
                    <Input
                        autoFocus
                        required
                        maxLength={120}
                        value={name}
                        onChange={(e) => setName(e.target.value)}
                    />
                </label>
            </DialogBody>
            <DialogFooter>
                <Button type="submit" disabled={!name.trim()}>
                    Save
                </Button>
            </DialogFooter>
        </form>
    )
}

/** A shared view shows each person only what they can open. */
function ShareDialog({ view: asked, close }: { view: View; close: () => void }) {
    const { views, projectKey } = useBoard()
    // The view as the board was read again after a change.
    const view = views.views.find((one) => one.id === asked.id) ?? asked
    const [copied, setCopied] = useState(false)
    const choice = (visibility: View["visibility"], name: string, about: string) => (
        <label className="flex items-start gap-2.5 rounded-md border border-line p-3 has-checked:border-primary">
            <input
                type="radio"
                name="visibility"
                aria-label={name}
                className="mt-1 w-auto"
                checked={view.visibility === visibility}
                onChange={() => views.share(view, visibility)}
            />
            <span>
                <span className="block font-medium">{name}</span>
                <span className="text-sm text-ink-faint">{about}</span>
            </span>
        </label>
    )
    return (
        <>
            <DialogHeader>
                <DialogTitle>Share “{view.name}”</DialogTitle>
            </DialogHeader>
            <DialogBody className="gap-2">
                {choice("private", "Only me", "A tab only you see.")}
                {choice(
                    "project",
                    "Everyone in " + projectKey,
                    "A tab for everyone in the project. They see only what they can open.",
                )}
            </DialogBody>
            <DialogFooter>
                <Button
                    variant="outline"
                    onClick={() => void views.copyLink(view).then(() => setCopied(true))}
                >
                    {copied ? "Link copied" : "Copy link"}
                </Button>
                <Button onClick={close}>Done</Button>
            </DialogFooter>
        </>
    )
}

export function ViewDialogs({ dialog, close }: { dialog: ViewDialog | null; close: () => void }) {
    const { views } = useBoard()
    const after = (run: () => void) => {
        run()
        close()
    }
    return (
        <Dialog open={!!dialog} onOpenChange={(open) => !open && close()}>
            <DialogContent size="sm">
                {dialog?.kind === "saveAs" && (
                    <NameDialog
                        title="Save as new view"
                        start={(views.active?.name ?? "View") + " (copy)"}
                        done={(name) => after(() => views.saveAsNew(name))}
                    />
                )}
                {dialog?.kind === "rename" && (
                    <NameDialog
                        title="Rename view"
                        start={dialog.view.name}
                        done={(name) => after(() => views.rename(dialog.view, name))}
                    />
                )}
                {dialog?.kind === "icon" && (
                    <>
                        <DialogHeader>
                            <DialogTitle>Icon for “{dialog.view.name}”</DialogTitle>
                        </DialogHeader>
                        <DialogBody>
                            <IconPicker
                                value={dialog.view.icon}
                                choose={(icon) => after(() => views.setIcon(dialog.view, icon))}
                            />
                        </DialogBody>
                    </>
                )}
                {dialog?.kind === "share" && <ShareDialog view={dialog.view} close={close} />}
            </DialogContent>
        </Dialog>
    )
}
