import { File, FileText, Image, Music, Video } from "@kam/ui/icons"
import { cn } from "@kam/ui"

export type Attachment = {
    id: string
    fileName: string
    sizeBytes: number
    mediaType: string
    sha256: string
    modifiedMs: number
    uploader: string
    createdAt: string
    /** 0 when the file was added to the item itself. */
    commentId: number
    /** The storage did not have it when someone last opened it. */
    missing?: boolean
    /** The same for all versions of a file. */
    versionOf?: string
    version?: number
}

export type Shown = Omit<Attachment, "commentId">

export const lost = "File missing"

/** Tells a lost file apart from one that only has no preview. */
export const isLost = (src: string) =>
    fetch(src, { headers: { Range: "bytes=0-0" } })
        .then((response) => {
            void response.body?.cancel()
            return response.status === 410
        })
        // A file that can't be reached at all is not known to be lost, so it only has no preview.
        .catch(() => false)

export const icons = {
    pdf: FileText,
    image: Image,
    video: Video,
    audio: Music,
    text: FileText,
    file: File,
}

export type Kind = keyof typeof icons

export const kindColors: Partial<Record<Kind, string>> = {
    pdf: cn("text-[#ed5b56]"),
    image: cn("text-[#238c75]"),
    video: cn("text-[#9166df]"),
}

/** SVG files are recognised as text, because their type comes from their first bytes. */
export const isSvg = (f: Pick<Attachment, "mediaType" | "fileName">) =>
    /\.svg$/i.test(f.fileName) && /^(text\/|image\/svg\+xml$)/.test(f.mediaType)

export function kind(f: Pick<Attachment, "mediaType" | "fileName">): Kind {
    const mime = f.mediaType
    if (isSvg(f)) return "image"
    if (mime === "application/pdf") return "pdf"
    if (mime?.startsWith("image/")) return "image"
    if (mime?.startsWith("video/")) return "video"
    if (mime?.startsWith("audio/")) return "audio"
    if (mime?.startsWith("text/")) return "text"
    // Older uploads lack a detected type. The extension only selects a decoder.
    const ext = f.fileName.split(".").pop()?.toLowerCase() ?? ""
    if (ext === "pdf") return "pdf"
    if (/^(jpg|jpeg|gif|png|webp|avif|bmp)$/.test(ext)) return "image"
    if (/^(mp4|webm|mov|m4v)$/.test(ext)) return "video"
    if (/^(mp3|wav|m4a|ogg|flac)$/.test(ext)) return "audio"
    if (/^(txt|md|csv|json|log|xml|yml|yaml|ts|js|css|go|py)$/.test(ext)) return "text"
    return "file"
}

export function bytes(n: number) {
    if (n < 1024) return n + " B"
    if (n < 1048576) return Math.round(n / 1024) + " KB"
    return (n / 1048576).toFixed(1) + " MB"
}

export function mediaDetails(el: HTMLVideoElement | HTMLAudioElement) {
    const length = Number.isFinite(el.duration)
        ? Math.floor(el.duration / 60) + ":" + String(Math.floor(el.duration % 60)).padStart(2, "0")
        : ""
    const size =
        el instanceof HTMLVideoElement && el.videoWidth
            ? el.videoWidth + " × " + el.videoHeight
            : ""
    return [size, length].filter(Boolean).join(" · ")
}

export const pages = (n: number) => n + (n === 1 ? " page" : " pages")
