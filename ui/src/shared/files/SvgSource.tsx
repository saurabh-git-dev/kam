import { useQuery } from "@tanstack/react-query"
import { Button } from "@kam/ui"
import { useState } from "react"
import { svgFileOptions } from "../api/hooks/files"
import { CopyText } from "../components/CopyLink"
import type { Shown } from "./Attachments/kinds"

/** More than this would make the page slow. Copy source always gives all of it. */
const maxShown = 200_000

/** The text of the SVG file in the preview, as it was attached. */
export function SvgSource({ file, src }: { file: Shown; src: string }) {
    const { data } = useQuery(svgFileOptions(src, file.sizeBytes))
    const [open, setOpen] = useState(false)
    if (!data) return null
    const { source } = data
    return (
        <>
            <div className="flex items-center justify-end gap-1 border-t px-3.5 py-1 text-xs">
                <Button
                    type="button"
                    variant="ghost"
                    size="xs"
                    aria-expanded={open}
                    onClick={() => setOpen(!open)}
                >
                    {open ? "Hide source" : "Show source"}
                </Button>
                <CopyText label="Copy source" text={() => source} />
            </div>
            {open && (
                <pre className="h-2/5 flex-none overflow-auto border-t bg-muted p-3.5 text-xs wrap-anywhere whitespace-pre-wrap">
                    {source.slice(0, maxShown)}
                    {source.length > maxShown && "\n… Shortened. Copy source gives all of it."}
                </pre>
            )}
        </>
    )
}
