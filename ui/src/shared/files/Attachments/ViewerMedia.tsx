import { useEffect, useRef, useState } from "react"
import { Pdf } from "../PdfPage"
import { refusedSvg, SvgPicture } from "../SvgPicture"
import { icons, isSvg, lost, mediaDetails, pages, type Kind, type Shown } from "./kinds"

function PlainText({ src, onError }: { src: string; onError: () => void }) {
    const [text, setText] = useState("Loading…")
    const failed = useRef(onError)
    useEffect(() => {
        failed.current = onError
    })
    useEffect(() => {
        const controller = new AbortController()
        fetch(src, { headers: { Range: "bytes=0-199999" }, signal: controller.signal })
            .then(async (response) => {
                if (!response.ok) throw new Error()
                const body = await response.text()
                const cut = response.status === 206 && body.length >= 199999
                setText(body + (cut ? "\n… Preview truncated" : ""))
            })
            .catch(() => {
                if (!controller.signal.aborted) failed.current()
            })
        return () => controller.abort()
    }, [src])
    return (
        <pre className="m-1.25 max-w-full self-start wrap-anywhere whitespace-pre-wrap text-[#f2f6ff]">
            {text}
        </pre>
    )
}

export function ViewerMedia({
    file,
    type,
    src,
    page,
    zoom,
    failed,
    gone,
    onPages,
    report,
    onError,
}: {
    file: Shown
    type: Kind
    src: string
    page: number
    zoom: number
    failed: boolean
    gone: boolean
    onPages: (n: number) => void
    report: (v: string) => void
    onError: () => void
}) {
    const stage = useRef<HTMLDivElement>(null)
    useEffect(() => {
        stage.current?.scrollTo(0, 0)
    }, [page])
    const [refused, setRefused] = useState(false)
    const Icon = icons[type]
    const shown = failed || type === "file" ? "fallback" : type
    const unshown = refused ? refusedSvg : "This file can’t be shown here"
    const fallback = gone ? lost : unshown
    return (
        <div
            ref={stage}
            className={
                "flex min-h-0 flex-1 overflow-auto bg-[#10131a] p-3.5 *:m-auto" +
                (shown === "pdf" ? " @container-size" : "")
            }
            style={{ "--zoom": zoom + "%" } as React.CSSProperties}
        >
            {shown === "fallback" && (
                <div className="grid justify-items-center gap-2.5 text-white [&_svg]:size-3.75">
                    <Icon />
                    <b>{fallback}</b>
                    {gone ? (
                        <span>
                            The storage no longer has this file. Attach it again if you still have
                            it.
                        </span>
                    ) : (
                        <a
                            href={src}
                            download={file.fileName}
                            className="rounded-md bg-white px-3 py-1.5 font-medium text-black hover:bg-white/90"
                        >
                            Download
                        </a>
                    )}
                </div>
            )}
            {shown === "pdf" && (
                <Pdf
                    src={src}
                    page={page}
                    zoom={zoom}
                    onCount={(n) => {
                        onPages(n)
                        report(pages(n))
                    }}
                    onError={onError}
                />
            )}
            {shown === "image" && isSvg(file) && (
                <SvgPicture
                    file={file}
                    src={src}
                    alt={file.fileName}
                    className="h-(--zoom) w-auto max-w-(--zoom) flex-none object-contain"
                    report={(text) => {
                        setRefused(text === refusedSvg)
                        report(text)
                    }}
                    onError={onError}
                >
                    <span role="status" className="text-white">
                        Loading…
                    </span>
                </SvgPicture>
            )}
            {shown === "image" && !isSvg(file) && (
                <img
                    alt={file.fileName}
                    src={src}
                    className="h-(--zoom) w-auto max-w-(--zoom) flex-none object-contain"
                    onLoad={(e) =>
                        report(e.currentTarget.naturalWidth + " × " + e.currentTarget.naturalHeight)
                    }
                    onError={onError}
                />
            )}
            {shown === "video" && (
                // oxlint-disable-next-line jsx-a11y/media-has-caption -- attached files come without captions
                <video
                    controls
                    playsInline
                    src={src}
                    className="max-h-full max-w-full"
                    onLoadedMetadata={(e) => report(mediaDetails(e.currentTarget))}
                    onError={onError}
                />
            )}
            {shown === "audio" && (
                // oxlint-disable-next-line jsx-a11y/media-has-caption -- attached files come without captions
                <audio
                    controls
                    src={src}
                    onLoadedMetadata={(e) => report(mediaDetails(e.currentTarget))}
                    onError={onError}
                />
            )}
            {shown === "text" && <PlainText src={src} onError={onError} />}
        </div>
    )
}
