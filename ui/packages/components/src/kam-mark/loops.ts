import { wait, type Critter } from "./critter"

// What the lively mark does for as long as something lasts: a wait, a doze, a pointing. Each returns how to stop it.
// With reduced motion the loading loops only move the eyes, from side to side.

type Stop = () => void

function loadingEyes(c: Critter): Stop {
    const start = performance.now()
    let frame = requestAnimationFrame(function sway(now) {
        c.look(Math.sin((now - start) / 700), 0)
        frame = requestAnimationFrame(sway)
    })
    return () => {
        cancelAnimationFrame(frame)
        c.look(0, 0)
    }
}

const loops = {
    /** Looks up and taps its chin with a slow sway: Pilot is thinking. */
    think(c: Critter): Stop {
        const run = { on: true }
        c.look(-0.8, -0.9)
        void (async () => {
            for (let side = 1; run.on; side = -side) {
                c.lean(4 * side)
                void c.move(
                    c.part("arm-l"),
                    [
                        { transform: "rotate(0)" },
                        { transform: "rotate(95deg)", offset: 0.3 },
                        { transform: "rotate(85deg)", offset: 0.45 },
                        { transform: "rotate(95deg)", offset: 0.6 },
                        { transform: "rotate(85deg)", offset: 0.75 },
                        { transform: "rotate(0)" },
                    ],
                    { duration: 1500 },
                )
                await wait(1600)
                if (run.on && side < 0) await c.blink()
            }
        })()
        return () => {
            run.on = false
            c.rest()
        }
    },
    /** Three balls: short waits in place, such as a panel or a list. */
    juggle(c: Critter): Stop {
        const colours = ["mark", "mark-sun", "mark-cheek"]
        const width = c.size
        const side = Math.max(3, Math.round(width * 0.16))
        const balls = colours.map((colour) => {
            const ball = document.createElement("span")
            Object.assign(ball.style, {
                position: "absolute",
                left: "0",
                top: "0",
                width: side + "px",
                height: side + "px",
                borderRadius: "50%",
                background: `var(--k-${colour})`,
                pointerEvents: "none",
            })
            c.host.appendChild(ball)
            return ball
        })
        const period = 1500
        const start = performance.now()
        let lastToss = -1
        let frame = requestAnimationFrame(function toss(now) {
            const phase = ((now - start) / period) * Math.PI * 2
            balls.forEach((ball, i) => {
                const a = phase + (i * Math.PI * 2) / 3
                const x = width * 0.5 + Math.cos(a) * width * 0.42
                const y =
                    width * 0.02 -
                    Math.max(0, Math.sin(a)) * width * 0.4 +
                    Math.max(0, -Math.sin(a)) * width * 0.06
                ball.style.transform = `translate(${x - side / 2}px,${y}px) scale(${Math.sin(a) > 0 ? 1 : 0.75})`
                if (i === 0) c.look(Math.cos(a), -Math.max(0, Math.sin(a)) * 0.9)
            })
            const tosses = Math.floor(((now - start) / period) * 3)
            if (tosses !== lastToss) {
                lastToss = tosses
                const left = tosses % 2 === 1
                void c.move(
                    c.part(left ? "arm-l" : "arm-r"),
                    [
                        { transform: "rotate(0)" },
                        { transform: `rotate(${left ? 60 : -60}deg)`, offset: 0.4 },
                        { transform: "rotate(0)" },
                    ],
                    { duration: 420, easing: "ease-out" },
                )
            }
            frame = requestAnimationFrame(toss)
        })
        return () => {
            cancelAnimationFrame(frame)
            for (const ball of balls) ball.remove()
            c.look(0, 0)
        }
    },
    /** Walks on the spot over a moving floor: a whole page's first load. */
    walk(c: Critter): Stop {
        if (c.calm) return loadingEyes(c)
        c.look(0.7, 0.1)
        const floor = document.createElement("span")
        Object.assign(floor.style, {
            position: "absolute",
            left: "-6px",
            right: "-6px",
            bottom: "-3px",
            height: "1.5px",
            opacity: ".55",
            pointerEvents: "none",
            background:
                "repeating-linear-gradient(90deg, var(--k-ink-faint) 0 5px, transparent 5px 10px)",
        })
        c.host.appendChild(floor)
        const options = { duration: 700, iterations: Infinity, easing: "ease-in-out" }
        const swing = [
            { transform: "rotate(18deg)" },
            { transform: "rotate(-18deg)" },
            { transform: "rotate(18deg)" },
        ]
        const running = [
            floor.animate([{ backgroundPosition: "0 0" }, { backgroundPosition: "-10px 0" }], {
                duration: 700,
                iterations: Infinity,
            }),
            c
                .part("hop")
                .animate(
                    [
                        { transform: "rotate(0) translateY(0)" },
                        { transform: "rotate(-7deg) translateY(-6px)" },
                        { transform: "rotate(0) translateY(0)" },
                        { transform: "rotate(7deg) translateY(-6px)" },
                        { transform: "rotate(0) translateY(0)" },
                    ],
                    options,
                ),
            c.part("squash").animate(
                ["1.05,.95", ".98,1.02", "1.05,.95", ".98,1.02", "1.05,.95"].map((s) => ({
                    transform: `scale(${s})`,
                })),
                options,
            ),
            c.part("arm-l").animate(swing, options),
            c.part("arm-r").animate(swing, options),
            c
                .part("tuft")
                .animate(
                    [
                        { transform: "rotate(-5deg)" },
                        { transform: "rotate(6deg)" },
                        { transform: "rotate(-5deg)" },
                    ],
                    { ...options, duration: 350 },
                ),
        ]
        return () => {
            for (const animation of running) animation.cancel()
            floor.remove()
            c.look(0, 0)
        }
    },
    /** Two hops and a back flip: only the very first load ever. */
    flip(c: Critter): Stop {
        if (c.calm) return loadingEyes(c)
        const run = { on: true }
        const hop = c.part("hop")
        void (async () => {
            while (run.on) {
                await c.hop(10, 480)
                if (!run.on) break
                await c.hop(10, 480)
                if (!run.on) break
                c.setFace("wide")
                const ms = 900
                hop.style.transformOrigin = "48px 58px"
                await Promise.all([
                    c.move(
                        hop,
                        [
                            { transform: "translateY(0) rotate(0)" },
                            {
                                transform: "translateY(0) rotate(0)",
                                offset: 0.15,
                                easing: "cubic-bezier(.2,.7,.4,1)",
                            },
                            {
                                transform: "translateY(-44px) rotate(-180deg)",
                                offset: 0.5,
                                easing: "cubic-bezier(.6,0,.85,.4)",
                            },
                            { transform: "translateY(0) rotate(-360deg)", offset: 0.85 },
                            { transform: "translateY(0) rotate(-360deg)" },
                        ],
                        { duration: ms },
                    ),
                    c.move(
                        c.part("squash"),
                        [
                            { transform: "scale(1,1)" },
                            { transform: "scale(1.16,.82)", offset: 0.15 },
                            { transform: "scale(.92,1.08)", offset: 0.3 },
                            { transform: "scale(1,1)", offset: 0.5 },
                            { transform: "scale(1.18,.82)", offset: 0.88 },
                            { transform: "scale(1,1)" },
                        ],
                        { duration: ms },
                    ),
                    ...(
                        [
                            ["arm-l", 140],
                            ["arm-r", -140],
                        ] as const
                    ).map(([arm, degrees]) =>
                        c.move(
                            c.part(arm),
                            [
                                { transform: "rotate(0)" },
                                { transform: `rotate(${degrees}deg)`, offset: 0.3 },
                                { transform: `rotate(${degrees}deg)`, offset: 0.75 },
                                { transform: "rotate(0)" },
                            ],
                            { duration: ms },
                        ),
                    ),
                ])
                hop.style.transformOrigin = "48px 97px"
                if (!run.on) break
                c.setFace("happy")
                await wait(500)
                c.setFace("open")
                await wait(250)
            }
        })()
        return () => {
            run.on = false
            c.setFace("open")
        }
    },
    /** Content and dozing, with z's: an empty inbox. */
    doze(c: Critter): Stop {
        c.setFace("sleepy")
        c.doze(true)
        return () => c.rest()
    },
    /** Leans toward the next step and points at it. */
    point(c: Critter): Stop {
        c.lean(7)
        c.look(1, 0.1)
        c.point(true)
        return () => c.rest()
    },
}

export type LoopName = keyof typeof loops

export function runLoop(c: Critter, loop: LoopName): Stop {
    return loops[loop](c)
}
