import type { SVGProps } from "react"

/** kam's send mark: a filled paper plane pointing right, with a notch at its back. It takes the text colour. */
export function SendPlane({ size = 16, ...props }: SVGProps<SVGSVGElement> & { size?: number }) {
    return (
        <svg
            width={size}
            height={size}
            viewBox="0 0 24 24"
            fill="currentColor"
            aria-hidden
            {...props}
        >
            <path d="M3.6 3.4a.9.9 0 0 1 1.02-.13l16.2 8a.9.9 0 0 1 0 1.62l-16.2 8a.9.9 0 0 1-1.25-1.06L5.9 12 3.37 4.17a.9.9 0 0 1 .23-.77Z" />
        </svg>
    )
}
