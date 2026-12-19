import { useEffect, useRef } from "react"

// Only a ring at the edge shows of what is inside: the inner box is cut out of the layer.
const ring = {
    padding: 2,
    WebkitMask: "linear-gradient(#000 0 0) content-box, linear-gradient(#000 0 0)",
    WebkitMaskComposite: "xor",
    mask: "linear-gradient(#000 0 0) content-box exclude, linear-gradient(#000 0 0)",
} as const

/**
 * The edge of something someone else changed: a steady ring in the accent colour, with a light that sweeps slowly
 * around it. It lies over the edge without taking clicks, so nothing moves and no text is hidden. Only the light's
 * rotation animates, which the browser does without repainting the page. With reduced motion the ring stays still.
 * The parent needs `relative`.
 */
export function Shimmer() {
    const light = useRef<HTMLSpanElement>(null)
    useEffect(() => {
        const node = light.current
        if (!node || matchMedia("(prefers-reduced-motion: reduce)").matches) return
        const motion = node.animate(
            [{ transform: "rotate(0turn)" }, { transform: "rotate(1turn)" }],
            {
                duration: 4000,
                iterations: Infinity,
            },
        )
        return () => motion.cancel()
    }, [])
    return (
        <span
            aria-hidden
            className="pointer-events-none absolute inset-0 rounded-[inherit] bg-[color-mix(in_srgb,var(--primary)_7%,transparent)] ring-[1.5px] ring-[color-mix(in_srgb,var(--primary)_65%,transparent)] ring-inset motion-reduce:ring-2 motion-reduce:ring-primary"
        >
            <span
                className="absolute inset-0 overflow-hidden rounded-[inherit] motion-reduce:hidden"
                style={ring}
            >
                <span
                    ref={light}
                    className="absolute top-1/2 left-1/2 mt-[-150%] ml-[-150%] aspect-square w-[300%]"
                    style={{
                        background:
                            "conic-gradient(from 0turn, transparent 0turn, var(--primary) 0.08turn, transparent 0.16turn, transparent 0.5turn, var(--primary) 0.58turn, transparent 0.66turn)",
                    }}
                />
            </span>
        </span>
    )
}
