import { useState } from "react"
import { Dialog, DialogContent, DialogDescription, DialogTitle } from "@kam/ui"
import { Download, Info, X } from "@kam/ui/icons"
import { FileDetails } from "./FileDetails"
import { SvgSource } from "../SvgSource"
import { icons, isLost, isSvg, kind, type Shown } from "./kinds"
import { DownloadTool, Tool } from "./Tool"
import { ViewerControls } from "./ViewerControls"
import { ViewerMedia } from "./ViewerMedia"

export function Viewer({
    file,
    src,
    count,
    index,
    move,
    close,
    meta,
    report,
}: {
    file: Shown
    src: string
    count: number
    index: number
    move: (step: number) => void
    close: () => void
    meta: string
    report: (v: string) => void
}) {
    const type = kind(file)
    const Icon = icons[type]
    const [page, setPage] = useState(1)
    const [pages, setPages] = useState(0)
    const [zoom, setZoom] = useState(100)
    const [info, setInfo] = useState(false)
    const [failed, setFailed] = useState(!!file.missing)
    const [gone, setGone] = useState(!!file.missing)
    const error = () => {
        setFailed(true)
        void isLost(src).then(setGone)
    }
    return (
        <Dialog
            open
            onOpenChange={(open) => {
                if (!open) close()
            }}
        >
            <DialogContent
                className="z-100 flex h-[92dvh] max-h-full w-[min(1180px,96vw)] max-w-full flex-col gap-0 overflow-hidden rounded-xl border bg-background p-0 text-[13px] text-foreground sm:max-w-full"
                overlayClassName="z-90 bg-black/60"
                showCloseButton={false}
                onKeyDown={(e) => {
                    if (
                        e.target instanceof HTMLMediaElement ||
                        e.shiftKey ||
                        e.ctrlKey ||
                        e.metaKey
                    )
                        return
                    if (e.key === "ArrowLeft") move(-1)
                    if (e.key === "ArrowRight") move(1)
                }}
            >
                <header className="flex items-center gap-2 border-b px-3.5 py-2.25 max-[760px]:gap-1 max-[760px]:p-2 [&>svg]:size-3.75">
                    <Icon />
                    <DialogTitle className="min-w-0 truncate text-sm">{file.fileName}</DialogTitle>
                    <DialogDescription className="whitespace-nowrap">
                        {index + 1} / {count}
                    </DialogDescription>
                    <span className="grow" />
                    <Tool name="File details" active={info} onClick={() => setInfo(!info)}>
                        <Info />
                    </Tool>
                    <DownloadTool name="Download" href={src} fileName={file.fileName}>
                        <Download />
                    </DownloadTool>
                    <Tool name="Close preview" onClick={close}>
                        <X />
                    </Tool>
                </header>
                <div className="relative flex min-h-0 flex-1">
                    <div className="flex min-w-0 flex-1 flex-col">
                        <ViewerMedia
                            file={file}
                            type={type}
                            src={src}
                            page={page}
                            zoom={zoom}
                            failed={failed}
                            gone={gone}
                            onPages={setPages}
                            report={report}
                            onError={error}
                        />
                        {isSvg(file) && !failed && <SvgSource file={file} src={src} />}
                        <ViewerControls
                            count={count}
                            move={move}
                            page={page}
                            pages={pages}
                            setPage={setPage}
                            zoom={
                                !failed && (type === "pdf" || type === "image") ? zoom : undefined
                            }
                            setZoom={setZoom}
                        />
                    </div>
                    {info && (
                        <FileDetails
                            file={file}
                            type={type}
                            src={src}
                            meta={meta}
                            onClose={() => setInfo(false)}
                        />
                    )}
                </div>
            </DialogContent>
        </Dialog>
    )
}
