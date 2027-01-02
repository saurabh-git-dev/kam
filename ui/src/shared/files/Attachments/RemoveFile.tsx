import {
    Button,
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from "@kam/ui"

export function RemoveFile({
    name,
    busy,
    onRemove,
    onClose,
}: {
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
            <DialogContent size="sm" className="z-100" overlayClassName="z-90">
                <DialogHeader>
                    <DialogTitle>Remove file?</DialogTitle>
                    <DialogDescription className="wrap-anywhere">
                        This will permanently delete {name}. Text that shows it will say “Not
                        available”.
                    </DialogDescription>
                </DialogHeader>
                <DialogFooter>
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
                </DialogFooter>
            </DialogContent>
        </Dialog>
    )
}
