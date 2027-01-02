import {
    Button,
    Dialog,
    DialogBody,
    DialogContent,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    Input,
    Label,
    Tabs,
    TabsContent,
    TabsList,
    TabsTrigger,
} from "@kam/ui"
import { Upload } from "@kam/ui/icons"
import { useId, useRef, useState, type FormEvent } from "react"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { useItemPanelUpload } from "../../hooks/useItemPanelWrite"
import { usePanel } from "./context"
import { addDialogSize } from "./styles"

export function AddAttachment({ close }: { close: () => void }) {
    const { detail, url, at, write, onSave } = usePanel()
    const upload = useItemPanelUpload(url, onSave)
    const input = useRef<HTMLInputElement>(null)
    const [drag, setDrag] = useState(false)
    const files = detail?.attachmentsEnabled ?? false
    const [tab, setTab] = useState(files ? "files" : "link")
    const linkForm = useId()
    function add(batch: FileList | null) {
        if (batch?.length) upload.mutate(Array.from(batch), { onSuccess: close })
    }
    function saveLink(event: FormEvent<HTMLFormElement>) {
        event.preventDefault()
        const form = new FormData(event.currentTarget)
        const body = { url: String(form.get("url")), title: String(form.get("title")) }
        write.mutate({ run: () => itemsApi.saveItemLink({ ...at, body }) }, { onSuccess: close })
    }
    return (
        <Dialog open onOpenChange={(open) => !open && close()}>
            <DialogContent size={addDialogSize} className="gap-3">
                <DialogHeader>
                    <DialogTitle>Add to this item</DialogTitle>
                </DialogHeader>
                <Tabs
                    value={tab}
                    onValueChange={(next) => setTab(String(next))}
                    className="contents"
                >
                    <TabsList className="mx-5">
                        <TabsTrigger value="files" disabled={!files}>
                            Files
                        </TabsTrigger>
                        <TabsTrigger value="link">Link</TabsTrigger>
                    </TabsList>
                    <DialogBody>
                        <TabsContent value="files" className="pt-2">
                            <button
                                type="button"
                                className={
                                    "flex w-full flex-col items-center gap-2 rounded-lg border border-dashed border-line px-4 py-8 text-sm text-ink-faint hover:bg-hover" +
                                    (drag ? " outline-2 outline-primary outline-dashed" : "")
                                }
                                disabled={upload.isPending}
                                onClick={() => input.current?.click()}
                                onDragOver={(e) => {
                                    e.preventDefault()
                                    setDrag(true)
                                }}
                                onDragLeave={() => setDrag(false)}
                                onDrop={(e) => {
                                    e.preventDefault()
                                    setDrag(false)
                                    add(e.dataTransfer.files)
                                }}
                            >
                                <Upload size={18} />
                                {upload.isPending
                                    ? "Uploading…"
                                    : "Choose files or drop them here, up to 200 MB each"}
                            </button>
                            <input
                                ref={input}
                                type="file"
                                hidden
                                multiple
                                aria-label="Attach files"
                                onChange={(e) => {
                                    add(e.target.files)
                                    e.target.value = ""
                                }}
                            />
                            <ErrorText error={upload.error} />
                        </TabsContent>
                        <TabsContent value="link" className="pt-2">
                            <form id={linkForm} className="grid gap-3" onSubmit={saveLink}>
                                <Label className="grid gap-1.5">
                                    URL
                                    <Input
                                        name="url"
                                        type="url"
                                        maxLength={2048}
                                        required
                                        autoFocus
                                        placeholder="https://"
                                    />
                                </Label>
                                <Label className="grid gap-1.5">
                                    Name (optional)
                                    <Input name="title" maxLength={200} />
                                </Label>
                                <ErrorText error={write.error} />
                            </form>
                        </TabsContent>
                    </DialogBody>
                </Tabs>
                <DialogFooter>
                    <Button type="button" variant="outline" onClick={close}>
                        Cancel
                    </Button>
                    {tab === "link" ? (
                        <Button type="submit" form={linkForm} disabled={write.isPending}>
                            Add link
                        </Button>
                    ) : (
                        <Button
                            type="button"
                            disabled={upload.isPending}
                            onClick={() => input.current?.click()}
                        >
                            Choose files
                        </Button>
                    )}
                </DialogFooter>
            </DialogContent>
        </Dialog>
    )
}
