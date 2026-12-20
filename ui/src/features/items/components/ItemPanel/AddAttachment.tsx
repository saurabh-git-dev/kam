import {
    Button,
    Dialog,
    DialogContent,
    DialogTitle,
    Input,
    Label,
    Tabs,
    TabsContent,
    TabsList,
    TabsTrigger,
} from "@kam/ui"
import { Upload } from "@kam/ui/icons"
import { useRef, useState, type FormEvent } from "react"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { useItemPanelUpload } from "../../hooks/useItemPanelWrite"
import { usePanel } from "./context"

/** Adds files or a link to the item: from the paperclip beside the description, or the + of its attachments. */
export function AddAttachment({ close }: { close: () => void }) {
    const { detail, url, at, write, onSave } = usePanel()
    const upload = useItemPanelUpload(url, onSave)
    const input = useRef<HTMLInputElement>(null)
    const [drag, setDrag] = useState(false)
    const files = detail?.attachmentsEnabled ?? false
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
            <DialogContent className="gap-3 sm:max-w-md">
                <DialogTitle>Add to this item</DialogTitle>
                <Tabs defaultValue={files ? "files" : "link"}>
                    <TabsList>
                        <TabsTrigger value="files" disabled={!files}>
                            Files
                        </TabsTrigger>
                        <TabsTrigger value="link">Link</TabsTrigger>
                    </TabsList>
                    <TabsContent value="files" className="pt-2">
                        <button
                            type="button"
                            className={
                                "flex w-full flex-col items-center gap-2 rounded-lg border border-dashed border-line px-4 py-8 text-sm text-muted-foreground hover:bg-muted" +
                                (drag ? " outline-2 outline-(--link) outline-dashed" : "")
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
                        <form className="grid gap-3" onSubmit={saveLink}>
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
                            <div className="flex justify-end gap-2">
                                <Button type="button" variant="outline" onClick={close}>
                                    Cancel
                                </Button>
                                <Button type="submit" disabled={write.isPending}>
                                    Add link
                                </Button>
                            </div>
                        </form>
                    </TabsContent>
                </Tabs>
            </DialogContent>
        </Dialog>
    )
}
