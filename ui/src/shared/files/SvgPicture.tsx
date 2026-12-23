import { cn } from "@kam/ui"
import { useQuery } from "@tanstack/react-query"
import { useEffect, useRef, useState, type ReactNode } from "react"
import { svgFileOptions } from "../api/hooks/files"
import type { Shown } from "./Attachments/kinds"

type Props = {
    file: Pick<Shown, "sizeBytes">
    src: string
    alt: string
    className?: string
    report: (size: string) => void
    onError: () => void
    /** Shown until the picture is there. */
    children: ReactNode
}

/** An attached SVG file. It only ever shows as a cleaned copy in an <img>, never as markup or from its address. */
export function SvgPicture({ file, src, alt, className, report, onError, children }: Props) {
    const { data, error } = useQuery(svgFileOptions(src, file.sizeBytes))
    const failed = useRef(onError)
    useEffect(() => {
        failed.current = onError
    })
    useEffect(() => {
        if (error) failed.current()
    }, [error])
    if (!data) return children
    return (
        <img
            src={data.picture}
            alt={alt}
            // Most drawings are dark lines without a background, which a dark one would hide.
            className={cn("bg-white", className)}
            onLoad={(e) =>
                report(e.currentTarget.naturalWidth + " × " + e.currentTarget.naturalHeight)
            }
            onError={onError}
        />
    )
}

/** The same, but read only once it is scrolled into view. */
export function LazySvgPicture(props: Props) {
    const holder = useRef<HTMLSpanElement>(null)
    const [seen, setSeen] = useState(false)
    useEffect(() => {
        if (!holder.current) return
        const observer = new IntersectionObserver((entries) => {
            if (entries.some((e) => e.isIntersecting)) {
                setSeen(true)
                observer.disconnect()
            }
        })
        observer.observe(holder.current)
        return () => observer.disconnect()
    }, [])
    return (
        <span ref={holder} className="block">
            {seen ? <SvgPicture {...props} /> : props.children}
        </span>
    )
}
