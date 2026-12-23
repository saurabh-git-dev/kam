import { useEffect, useRef, useState } from "react"
import { Play } from "@kam/ui/icons"
import { Pdf } from "../PdfPage"
import { SvgPicture } from "../SvgPicture"
import { icons, isLost, isSvg, kind, lost, mediaDetails, pages, type Shown } from "./kinds"
import { cn } from "@kam/ui"

export function VideoFrame({
    src,
    report,
    onError,
    className,
}: {
    src: string
    report: (s: string) => void
    onError: () => void
    className?: string
}) {
    const canvas = useRef<HTMLCanvasElement>(null)
    const callbacks = useRef({ report, onError })
    useEffect(() => {
        callbacks.current = { report, onError }
    })
    useEffect(() => {
        const video = document.createElement("video")
        video.muted = true
        video.playsInline = true
        video.preload = "metadata"
        const listening = new AbortController()
        const { signal } = listening
        function release() {
            listening.abort()
            video.removeAttribute("src")
            video.load()
        }
        video.addEventListener(
            "error",
            () => {
                release()
                callbacks.current.onError()
            },
            { signal },
        )
        video.addEventListener(
            "loadedmetadata",
            () => {
                callbacks.current.report(mediaDetails(video))
                video.currentTime = Number.isFinite(video.duration)
                    ? Math.min(0.35, video.duration / 2)
                    : 0.1
            },
            { signal },
        )
        video.addEventListener(
            "seeked",
            () => {
                const node = canvas.current
                const ctx = node?.getContext("2d")
                if (!node || !ctx || !video.videoWidth || !video.videoHeight) {
                    release()
                    callbacks.current.onError()
                    return
                }
                const ratio = Math.min(1, 480 / Math.max(video.videoWidth, video.videoHeight))
                node.width = Math.max(1, Math.round(video.videoWidth * ratio))
                node.height = Math.max(1, Math.round(video.videoHeight * ratio))
                ctx.drawImage(video, 0, 0, node.width, node.height)
                release()
            },
            { signal },
        )
        video.src = src + "?thumbnail=video"
        return release
    }, [src])
    return <canvas ref={canvas} aria-label="Video thumbnail" className={className} />
}

const tile = cn(
    "relative grid aspect-[1.85] place-items-center overflow-hidden text-muted-foreground [&>img]:absolute [&>img]:size-full [&>img]:object-cover [&>svg]:size-8",
)
const tiles = {
    grid: tile,
    list: tile + " w-16.25 flex-none rounded-md",
}
const play = cn(
    "absolute grid place-items-center rounded-full border border-white/60 bg-[#121625b5] text-white [&_svg]:size-3.75",
)

export function Thumb({
    file,
    src,
    report,
    layout,
}: {
    file: Shown
    src: string
    report: (text: string) => void
    layout?: keyof typeof tiles
}) {
    const type = kind(file)
    const Icon = icons[type]
    const ref = useRef<HTMLSpanElement>(null)
    const [load, setLoad] = useState(false)
    const [failed, setFailed] = useState(false)
    const fail = () => {
        setFailed(true)
        void isLost(src).then((gone) => gone && report(lost))
    }
    useEffect(() => {
        if (!ref.current || file.missing || (type !== "video" && file.sizeBytes > 12_000_000))
            return
        const observer = new IntersectionObserver((entries) => {
            if (entries.some((e) => e.isIntersecting)) {
                setLoad(true)
                observer.disconnect()
            }
        })
        observer.observe(ref.current)
        return () => observer.disconnect()
    }, [file.missing, file.sizeBytes, type])
    const list = layout === "list"
    let shown = <Icon />
    if (load && !failed && type === "pdf")
        shown = (
            <Pdf
                src={src}
                thumbnail
                className={layout && "absolute top-[9%] w-[68%] shadow-[0_2px_10px_#1123]"}
                onCount={(n) => report(pages(n))}
                onError={fail}
            />
        )
    if (load && !failed && isSvg(file))
        shown = (
            <SvgPicture file={file} src={src} alt="" report={report} onError={fail}>
                <Icon />
            </SvgPicture>
        )
    else if (load && !failed && type === "image")
        shown = (
            <img
                alt=""
                src={src}
                onLoad={(e) =>
                    report(e.currentTarget.naturalWidth + " × " + e.currentTarget.naturalHeight)
                }
                onError={fail}
            />
        )
    if (load && !failed && type === "video")
        shown = (
            <>
                <VideoFrame
                    src={src}
                    report={report}
                    onError={fail}
                    className={layout && "absolute inset-0 size-full object-cover"}
                />
                <i className={layout && play + (list ? " p-0.75" : " p-2.25")}>
                    <Play />
                </i>
            </>
        )
    return (
        <span
            ref={ref}
            className={layout && tiles[layout] + (type === "pdf" ? " bg-[#e8eaf0]" : " bg-muted")}
        >
            {shown}
            {type === "pdf" && !list && (
                <b
                    className={
                        layout &&
                        "absolute right-1.5 bottom-1.5 rounded-sm bg-[#cc4545] px-1.25 py-px text-[10px] text-white"
                    }
                >
                    PDF
                </b>
            )}
        </span>
    )
}
