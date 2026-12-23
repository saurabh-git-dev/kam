import { useEffect, useState, type MouseEvent } from "react"
import { createPortal } from "react-dom"
import { useQuery } from "@tanstack/react-query"
import { Download, File as FileIcon, Play } from "@kam/ui/icons"
import { bytes, isSvg, kind, Thumb, VideoFrame, Viewer, type Attachment } from "./Attachments"
import { batchLoader, currentWorkspace } from "../lib/batch"
import { wikiApi } from "../api/hooks/wiki"
import { cn } from "@kam/ui"
import { LazySvgPicture } from "./SvgPicture"

type TextFileInfo = Omit<Attachment, "commentId">
const load = batchLoader<TextFileInfo>(
    async (ids) => (await wikiApi.textFiles({ id: ids.getAll("id") })).items,
)

const placed = cn(
    "my-1 max-w-full overflow-hidden rounded-lg align-top group-[.selected]/file:outline-2 group-[.selected]/file:outline-offset-1 group-[.selected]/file:outline-primary",
)
const frame = placed + " inline-block"
const shown = cn("m-0 block size-auto max-h-120 max-w-full rounded-lg border")
export const card =
    placed + " inline-flex items-center gap-2 border px-2.5 py-1.75 text-foreground no-underline"
const hover = cn("hover:border-(--link)")
export const title = cn("truncate text-[13px] font-medium")
export const note = cn("text-[11px] whitespace-nowrap text-muted-foreground")

function TextStart({ src }: { src: string }) {
    const [text, setText] = useState("")
    useEffect(() => {
        const controller = new AbortController()
        fetch(src, { headers: { Range: "bytes=0-1499" }, signal: controller.signal })
            .then((response) => (response.ok ? response.text() : ""))
            .then((body) => setText(body.slice(0, 1500).split("\n").slice(0, 8).join("\n")))
            // Without its start the file still shows, as a card with its name.
            .catch(() => {})
        return () => controller.abort()
    }, [src])
    return (
        <span className="block px-2.5 py-2 font-mono text-[11px]/normal whitespace-pre">
            {text}
        </span>
    )
}

export function TextFile({
    id,
    name,
    still = false,
}: {
    id: string
    name: string
    still?: boolean
}) {
    const { data: file } = useQuery({
        queryKey: ["text-file", currentWorkspace(), id],
        queryFn: () => load(id),
        staleTime: 30_000,
        retry: false,
    })
    // The preview opens outside the text, so styles for text do not reach it.
    const [viewer, setViewer] = useState<Element | null>(null)
    const [playing, setPlaying] = useState(false)
    const [failed, setFailed] = useState(false)
    const [meta, setMeta] = useState("")
    if (!file)
        return (
            <span
                className={card}
                title={file === null ? "This file was deleted, or you can’t open it." : undefined}
            >
                <FileIcon size={16} /> <b className={title}>{name || "File"}</b>
                {file === null && <small className={note}>File unavailable</small>}
            </span>
        )
    const src = "/api/v1/files/" + id
    const type = failed ? "file" : kind(file)
    const label = "Open " + file.fileName
    // While writing, a click selects the file instead of opening it.
    const show = still
        ? undefined
        : (event: MouseEvent) =>
              setViewer(event.currentTarget.closest("[role=dialog]") ?? document.body)
    return (
        <>
            {type === "image" ? (
                <button
                    type="button"
                    className={frame + " " + hover}
                    aria-label={label}
                    title={file.fileName}
                    onClick={show}
                >
                    {isSvg(file) ? (
                        <LazySvgPicture
                            file={file}
                            src={src}
                            alt={name}
                            className={shown}
                            report={setMeta}
                            onError={() => setFailed(true)}
                        >
                            <span className={card}>
                                <FileIcon size={16} /> <b className={title}>{file.fileName}</b>
                            </span>
                        </LazySvgPicture>
                    ) : (
                        <img
                            src={src}
                            alt={name}
                            loading="lazy"
                            className={shown}
                            onError={() => setFailed(true)}
                        />
                    )}
                </button>
            ) : type === "video" && playing ? (
                // oxlint-disable-next-line jsx-a11y/media-has-caption -- attached files come without captions
                <video
                    className={frame + " " + shown}
                    src={src}
                    controls
                    autoPlay
                    playsInline
                    onError={() => setFailed(true)}
                />
            ) : type === "video" ? (
                <button
                    type="button"
                    className={frame + " relative " + hover}
                    aria-label={"Play " + file.fileName}
                    title={file.fileName}
                    onClick={still ? undefined : () => setPlaying(true)}
                >
                    <VideoFrame
                        src={src}
                        report={setMeta}
                        onError={() => setFailed(true)}
                        className={shown}
                    />
                    <i className="absolute inset-0 grid place-content-center [&_svg]:box-content [&_svg]:rounded-full [&_svg]:bg-[#000a] [&_svg]:p-3 [&_svg]:text-white">
                        <Play size={22} />
                    </i>
                </button>
            ) : type === "audio" ? (
                <span className={card}>
                    {/* oxlint-disable-next-line jsx-a11y/media-has-caption -- attached files come without captions */}
                    <audio src={src} controls preload="none" aria-label={file.fileName} />
                    <b className={title}>{file.fileName}</b>
                </span>
            ) : type === "pdf" || type === "text" ? (
                <button
                    type="button"
                    className={frame + " w-75 border text-left " + hover}
                    aria-label={label}
                    onClick={show}
                >
                    <span className="block h-32.5 overflow-hidden bg-muted [&_b]:hidden [&_canvas]:block [&_canvas]:size-auto [&_canvas]:max-h-120 [&_canvas]:max-w-full [&_canvas]:rounded-lg [&_canvas]:border">
                        {type === "pdf" ? (
                            <Thumb file={file} src={src} report={setMeta} />
                        ) : (
                            <TextStart src={src} />
                        )}
                    </span>
                    <span className="grid px-2.5 py-1.5">
                        <b className={title}>{file.fileName}</b>
                        <small className={note}>
                            {[bytes(file.sizeBytes), meta].filter(Boolean).join(" · ")}
                        </small>
                    </span>
                </button>
            ) : (
                <a
                    className={card + " " + hover}
                    href={still ? undefined : src}
                    download={file.fileName}
                    aria-label={"Download " + file.fileName}
                >
                    <FileIcon size={16} /> <b className={title}>{file.fileName}</b>{" "}
                    <small className={note}>
                        {[bytes(file.sizeBytes), isSvg(file) && meta].filter(Boolean).join(" · ")}
                    </small>
                    <Download size={14} />
                </a>
            )}
            {viewer &&
                createPortal(
                    <Viewer
                        file={file}
                        src={src}
                        count={1}
                        index={0}
                        meta={meta}
                        report={setMeta}
                        move={() => {}}
                        close={() => setViewer(null)}
                    />,
                    viewer,
                )}
        </>
    )
}
