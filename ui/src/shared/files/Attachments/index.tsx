import { useRef, useState } from "react"
import { Button } from "@kam/ui"
import { LayoutGrid, List, Paperclip, Plus } from "@kam/ui/icons"
import { byVersion } from "../versions"
import { EarlierVersions } from "./EarlierVersions"
import { FileCard } from "./FileCard"
import type { Attachment } from "./kinds"
import { RemoveFile } from "./RemoveFile"
import { Tool } from "./Tool"
import { Viewer } from "./Viewer"

export { CommentFiles } from "./CommentFiles"
export { bytes, kind, type Attachment } from "./kinds"
export { Thumb, VideoFrame } from "./Thumb"
export { Viewer } from "./Viewer"

/** The files of an item or a page: a grid or a list, a preview, versions, and adding and removing. */
export function Attachments({
    files: all,
    base,
    canEdit,
    busy,
    compact = false,
    versions = false,
    upload,
    remove,
}: {
    files: Attachment[]
    base: string
    canEdit: boolean
    busy: boolean
    /** Always a list, for narrow places. */
    compact?: boolean
    /** Shows only the newest of the files with one name, and the others under it. */
    versions?: boolean
    upload: (files: File[]) => void
    remove: (id: string) => void
}) {
    const [chosen, setList] = useState(() => localStorage.getItem("kam.fileLayout") === "list")
    const list = compact || chosen
    const [removing, setRemoving] = useState<Attachment | null>(null)
    const [viewer, setViewer] = useState("")
    const [drag, setDrag] = useState(false)
    const [meta, setMeta] = useState<Record<string, string>>({})
    const input = useRef<HTMLInputElement>(null)
    const groups = versions
        ? byVersion(all)
        : all.map((latest) => ({ latest, earlier: [] as Attachment[] }))
    const files = groups.map((group) => group.latest)
    // The preview goes through the files of the list it was opened from.
    const old = groups.find((group) => group.earlier.some((one) => one.id === viewer))
    const viewed = old ? [old.latest, ...old.earlier] : files
    const index = viewed.findIndex((f) => f.id === viewer)
    const report = (id: string) => (value: string) => setMeta((was) => ({ ...was, [id]: value }))
    const versioned = (file: Attachment) =>
        groups.some((one) => one.earlier.length && [one.latest, ...one.earlier].includes(file))
    function layout(value: boolean) {
        setList(value)
        localStorage.setItem("kam.fileLayout", value ? "list" : "grid")
    }
    function add(batch: FileList) {
        if (canEdit && !busy && batch.length) upload(Array.from(batch))
    }
    return (
        // oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- files dropped anywhere on the list
        <section
            className={
                "@container text-[13px]" +
                (drag ? " outline-2 outline-(--link) outline-dashed" : "")
            }
            aria-label="Attachments"
            onDragOver={(e) => {
                e.preventDefault()
                setDrag(canEdit && !busy)
            }}
            onDragLeave={() => setDrag(false)}
            onDrop={(e) => {
                e.preventDefault()
                setDrag(false)
                add(e.dataTransfer.files)
            }}
        >
            <h3 className="mb-2 flex items-center gap-1.5 text-sm font-semibold [&>svg]:size-3.75">
                <Paperclip />
                Files
                <small className="rounded-sm bg-soft px-1.25 text-[11px] font-normal text-muted-foreground">
                    {files.length}
                </small>
                <span className="grow" />
                {!compact && !!files.length && (
                    <>
                        <Tool name="Grid view" active={!list} onClick={() => layout(false)}>
                            <LayoutGrid />
                        </Tool>
                        <Tool name="List view" active={list} onClick={() => layout(true)}>
                            <List />
                        </Tool>
                    </>
                )}
                {canEdit && (
                    <>
                        <Button
                            variant="outline"
                            size="xs"
                            className="ml-1"
                            disabled={busy}
                            title="Attach files up to 200 MB each"
                            onClick={() => input.current?.click()}
                        >
                            <Plus />
                            Attach
                        </Button>
                        <input
                            ref={input}
                            type="file"
                            hidden
                            multiple
                            aria-label="Attach files"
                            onChange={(e) => {
                                if (e.target.files) add(e.target.files)
                                e.target.value = ""
                            }}
                        />
                    </>
                )}
            </h3>
            <div className={list ? "" : "grid grid-cols-3 gap-2.5 @max-[440px]:grid-cols-2"}>
                {groups.map(({ latest: f, earlier }) => (
                    <div key={f.id} className="min-w-0">
                        <FileCard
                            file={f}
                            src={base + f.id}
                            layout={list ? "list" : "grid"}
                            meta={meta[f.id]}
                            report={report(f.id)}
                            canEdit={canEdit}
                            busy={busy}
                            onOpen={() => setViewer(f.id)}
                            onRemove={() => setRemoving(f)}
                        />
                        {earlier.length > 0 && (
                            <EarlierVersions
                                files={earlier}
                                base={base}
                                canEdit={canEdit}
                                busy={busy}
                                onOpen={(file) => setViewer(file.id)}
                                onRemove={setRemoving}
                            />
                        )}
                    </div>
                ))}
            </div>
            {removing && canEdit && (
                <RemoveFile
                    name={
                        versioned(removing)
                            ? "version " +
                              removing.version +
                              " of " +
                              removing.fileName +
                              ". The other versions stay"
                            : removing.fileName
                    }
                    busy={busy}
                    onRemove={() => remove(removing.id)}
                    onClose={() => setRemoving(null)}
                />
            )}
            {index >= 0 && (
                <Viewer
                    key={viewer}
                    file={viewed[index]}
                    src={base + viewer}
                    count={viewed.length}
                    index={index}
                    meta={meta[viewer]}
                    report={report(viewer)}
                    move={(step) =>
                        setViewer(viewed[(index + step + viewed.length) % viewed.length].id)
                    }
                    close={() => setViewer("")}
                />
            )}
        </section>
    )
}
