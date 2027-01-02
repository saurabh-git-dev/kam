import type { CSSProperties } from "react"
import { markBody, markTuft } from "./paths"

// The lively mark's drawing. Every moving part has a data-part that the engine (critter.ts) finds; each transforms
// around a point of the drawing's own square.

const at = (x: number, y: number, more?: CSSProperties): CSSProperties => ({
    transformBox: "view-box",
    transformOrigin: `${x}px ${y}px`,
    ...more,
})
const glide = (seconds: number, curve: string) => `transform ${seconds}s ${curve}`
const eyeMove = glide(0.22, "cubic-bezier(.3,.7,.4,1)")
const faceFade: CSSProperties = { transition: "opacity .15s" }
const curve = {
    fill: "none",
    strokeWidth: 3.4,
    strokeLinecap: "round",
    className: "stroke-white",
} as const

/** One eye: white, a pupil that moves and a lid that comes down over it. */
function Eye({ id, x, lid, flat }: { id: string; x: number; lid: "a" | "b"; flat: boolean }) {
    return (
        <g data-part="shift" style={at(x, 48, { transition: eyeMove })}>
            <g data-part="eye" style={at(x, 48)}>
                <g clipPath={`url(#${id}-${lid})`}>
                    <ellipse
                        cx={x}
                        cy={48}
                        rx={4.6}
                        ry={9}
                        transform={`rotate(7 ${x} 48)`}
                        className={flat ? "fill-mark-eye" : "fill-white"}
                    />
                    <g data-part="pupil" style={at(x, 48, { transition: eyeMove })}>
                        <ellipse
                            cx={x + 0.3}
                            cy={49}
                            rx={2.9}
                            ry={5.3}
                            transform={`rotate(7 ${x} 48)`}
                            className={flat ? "fill-mark-pupil" : "fill-mark-navy"}
                        />
                        <circle cx={x - 0.7} cy={46} r={1.2} className="fill-white" />
                    </g>
                    <rect
                        data-part={"lid-" + lid}
                        x={x - 9}
                        y={26}
                        width={18}
                        height={13}
                        className={flat ? "fill-mark" : "fill-mark-lid"}
                        style={at(x, 39, { transition: "transform .3s ease" })}
                    />
                </g>
            </g>
        </g>
    )
}

export function CharacterSvg({
    id,
    size,
    flat,
    pupils,
}: {
    id: string
    size: number
    flat: boolean
    pupils: boolean
}) {
    const paint = { fill: flat ? "var(--k-mark)" : `url(#${id}-g)` }
    return (
        <svg
            viewBox="0 0 100 100"
            width={size}
            height={size}
            aria-hidden
            focusable={false}
            className="block overflow-visible"
        >
            <defs>
                <radialGradient
                    id={id + "-g"}
                    gradientUnits="userSpaceOnUse"
                    cx={32}
                    cy={24}
                    r={82}
                >
                    <stop offset={0} style={{ stopColor: "var(--k-mark-light)" }} />
                    <stop offset={0.45} style={{ stopColor: "var(--k-mark)" }} />
                    <stop offset={1} style={{ stopColor: "var(--k-mark-deep)" }} />
                </radialGradient>
                {(["a", "b"] as const).map((lid, i) => (
                    <clipPath key={lid} id={`${id}-${lid}`}>
                        <ellipse
                            cx={[53, 70][i]}
                            cy={48}
                            rx={4.6}
                            ry={9}
                            transform={`rotate(7 ${[53, 70][i]} 48)`}
                        />
                    </clipPath>
                ))}
            </defs>
            {!flat && (
                <ellipse
                    data-part="shadow"
                    cx={46}
                    cy={99}
                    rx={31}
                    ry={3.2}
                    className="fill-mark-shadow"
                    style={at(46, 99)}
                />
            )}
            <g data-part="hop" style={at(48, 97)}>
                <g
                    data-part="lean"
                    style={at(48, 97, { transition: glide(0.5, "cubic-bezier(.3,1.5,.5,1)") })}
                >
                    <g data-part="squash" style={at(48, 97)}>
                        <g data-part="breath" style={at(48, 97)}>
                            <g
                                data-part="arm-l"
                                style={at(20, 58)}
                                display={flat ? "none" : undefined}
                            >
                                <ellipse
                                    cx={15}
                                    cy={66}
                                    rx={3.8}
                                    ry={8.5}
                                    transform="rotate(28 15 66)"
                                    style={paint}
                                />
                            </g>
                            <g
                                data-part="arm-r"
                                style={at(81, 56)}
                                display={flat ? "none" : undefined}
                            >
                                <ellipse
                                    cx={86}
                                    cy={64}
                                    rx={3.8}
                                    ry={8.5}
                                    transform="rotate(-28 86 64)"
                                    style={paint}
                                />
                            </g>
                            <g data-part="tuft" style={at(66, 17)}>
                                <path style={paint} d={markTuft} />
                            </g>
                            <path style={paint} d={markBody} />
                            {!flat && (
                                <ellipse
                                    cx={32}
                                    cy={35}
                                    rx={10}
                                    ry={4.2}
                                    transform="rotate(-40 32 35)"
                                    className="fill-white"
                                    opacity={0.2}
                                />
                            )}
                            <g
                                data-part="cheeks"
                                className="fill-mark-cheek"
                                opacity={0}
                                style={{ transition: "opacity .3s" }}
                            >
                                <ellipse cx={45} cy={61} rx={4.2} ry={2.4} />
                                <ellipse cx={77} cy={61} rx={4.2} ry={2.4} />
                            </g>
                            <g
                                data-part="eyes"
                                style={at(61.5, 48, {
                                    transition: glide(0.25, "cubic-bezier(.3,1.6,.5,1)"),
                                })}
                            >
                                <g
                                    data-face="open"
                                    style={faceFade}
                                    className={pupils ? undefined : "**:data-[part=pupil]:hidden"}
                                >
                                    <Eye id={id} x={53} lid="a" flat={flat} />
                                    <Eye id={id} x={70} lid="b" flat={flat} />
                                </g>
                                <g data-face="happy" opacity={0} style={faceFade} {...curve}>
                                    <path d="M48.6 50.5Q53.4 42 58 50" />
                                    <path d="M65.6 50.5Q70.4 42 75 50" />
                                </g>
                                <g data-face="sleep" opacity={0} style={faceFade} {...curve}>
                                    <path d="M48.6 48Q53.4 53 58 48" />
                                    <path d="M65.6 48Q70.4 53 75 48" />
                                </g>
                            </g>
                            <path
                                data-part="drop"
                                d="M89 30q3.5 5.5 0 8q-3.5-2.5 0-8z"
                                className="fill-mark-drop"
                                opacity={0}
                                style={at(89, 34)}
                            />
                        </g>
                    </g>
                </g>
            </g>
        </svg>
    )
}
