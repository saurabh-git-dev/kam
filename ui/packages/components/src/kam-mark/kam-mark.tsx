import type { SVGProps } from "react"
import { cn } from "../lib/utils"
import { eyeCentres, eyeY, markBody, markTuft } from "./paths"

/**
 * kam's mark, flat and still: the logo, Pilot's face and wherever the lively mark is off. The body is royal blue in
 * both themes; the eyes are white, and deep navy in dark mode.
 */
export function KamMark({
    size = 16,
    className,
    ...props
}: { size?: number } & Omit<SVGProps<SVGSVGElement>, "children">) {
    return (
        <svg
            viewBox="0 0 100 100"
            width={size}
            height={size}
            aria-hidden
            focusable={false}
            className={cn("pointer-events-none shrink-0", className)}
            {...props}
        >
            <path className="fill-mark" d={markBody + markTuft} />
            {eyeCentres.map((x) => (
                <ellipse
                    key={x}
                    cx={x}
                    cy={eyeY}
                    rx={4.6}
                    ry={9}
                    transform={`rotate(7 ${x} ${eyeY})`}
                    className="fill-mark-eye"
                />
            ))}
        </svg>
    )
}
