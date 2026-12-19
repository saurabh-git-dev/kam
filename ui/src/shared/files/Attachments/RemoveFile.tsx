import { Button, Dialog, DialogContent, DialogDescription, DialogTitle } from "@kam/ui"

/** Asks before a file is deleted for good. */
export function RemoveFile({
    name,
    busy,
    onRemove,
    onClose,
}: {
    /** The file, or which version of it, in words. */
    name: string
    busy: boolean
    onRemove: () => void
    onClose: () => void
}) {
    return (
        <Dialog
            open
            onOpenChange={(open) => {
                if (!open) onClose()
            }}
        >
            <DialogContent className="z-100" overlayClassName="z-90">
                <DialogTitle>Remove file?</DialogTitle>
                <DialogDescription className="wrap-anywhere">
                    This will permanently delete {name}. Text that shows it will say “Not
                    available”.
                </DialogDescription>
                <div className="flex justify-end gap-2">
                    <Button variant="outline" autoFocus onClick={onClose}>
                        Cancel
                    </Button>
                    <Button
                        variant="destructive"
                        disabled={busy}
                        onClick={() => {
                            onRemove()
                            onClose()
                        }}
                    >
                        Remove file
                    </Button>
                </div>
            </DialogContent>
        </Dialog>
    )
}
