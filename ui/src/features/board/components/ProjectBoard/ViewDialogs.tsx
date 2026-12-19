import type { View } from "@kam/api"
import { Button, Dialog, DialogContent, DialogTitle, Input } from "@kam/ui"
import { useState } from "react"
import { IconPicker } from "../../../../shared/components/IconPicker"
import { useBoard } from "../../hooks/useBoardContext"

/** What a dialog of the tabs is for, and the view it is about. */
export type ViewDialog = { kind: "saveAs" } | { kind: "rename" | "icon" | "share"; view: View }

const footer = "mt-4 flex justify-end gap-2"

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
            onSubmit={(event) => {
                event.preventDefault()
                if (name.trim()) done(name.trim())
            }}
        >
            <DialogTitle>{title}</DialogTitle>
            <label className="mt-3 grid gap-1 text-sm">
                Name
                <Input
                    autoFocus
                    required
                    maxLength={120}
                    value={name}
                    onChange={(e) => setName(e.target.value)}
                />
            </label>
            <footer className={footer}>
                <Button type="submit" disabled={!name.trim()}>
                    Save
                </Button>
            </footer>
        </form>
    )
}

/** Who has a view as a tab: its owner only, or everyone in the project, who see only what they can open. */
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
                <span className="text-sm text-muted">{about}</span>
            </span>
        </label>
    )
    return (
        <>
            <DialogTitle>Share “{view.name}”</DialogTitle>
            <div className="mt-3 grid gap-2">
                {choice("private", "Only me", "A tab only you see.")}
                {choice(
                    "project",
                    "Everyone in " + projectKey,
                    "A tab for everyone in the project. They see only what they can open.",
                )}
            </div>
            <footer className={footer}>
                <Button
                    variant="outline"
                    onClick={() => void views.copyLink(view).then(() => setCopied(true))}
                >
                    {copied ? "Link copied" : "Copy link"}
                </Button>
                <Button onClick={close}>Done</Button>
            </footer>
        </>
    )
}

/** The dialogs of the tabs: saving as a new view, renaming, an icon, and sharing. */
export function ViewDialogs({ dialog, close }: { dialog: ViewDialog | null; close: () => void }) {
    const { views } = useBoard()
    const after = (run: () => void) => {
        run()
        close()
    }
    return (
        <Dialog open={!!dialog} onOpenChange={(open) => !open && close()}>
            <DialogContent className="max-w-md">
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
                        <DialogTitle>Icon for “{dialog.view.name}”</DialogTitle>
                        <div className="mt-3">
                            <IconPicker
                                value={dialog.view.icon}
                                choose={(icon) => after(() => views.setIcon(dialog.view, icon))}
                            />
                        </div>
                    </>
                )}
                {dialog?.kind === "share" && <ShareDialog view={dialog.view} close={close} />}
            </DialogContent>
        </Dialog>
    )
}
