// The lively mark's engine: the poses and the small moves that the moods (moods.ts) are made of. Plain Web
// Animations on the parts of CharacterSvg. With `calm` (reduced motion) nothing moves; only the face changes.

import { armOut, armUp } from "./arms"

export type Face = "open" | "happy" | "sleep" | "sleepy" | "sad" | "wide" | "squint"

export const wait = (ms: number) => new Promise<void>((done) => setTimeout(done, ms))
export const settle = (animation: Animation) =>
    // A cancelled animation (the part left the page) has nothing left to wait for.
    animation.finished.then(
        () => undefined,
        () => undefined,
    )

const lids: Partial<Record<Face, [string, string]>> = {
    sad: ["translateY(7px) rotate(-18deg)", "translateY(7px) rotate(18deg)"],
    sleepy: ["translateY(8px)", "translateY(8px)"],
    squint: ["translateY(5px)", "translateY(5px)"],
}

export class Critter {
    readonly host: HTMLElement
    readonly size: number
    calm: boolean
    busy = false
    face: Face = "open"
    private breath?: Animation
    private dozing?: ReturnType<typeof setInterval>

    constructor(host: HTMLElement, size: number, calm: boolean) {
        this.host = host
        this.size = size
        this.calm = calm
        this.breathe()
    }

    part<T extends Element = SVGGElement>(name: string) {
        return this.host.querySelector<T>(`[data-part="${name}"]`)!
    }
    private parts(name: string) {
        return [...this.host.querySelectorAll<SVGGElement>(`[data-part="${name}"]`)]
    }

    /** Runs one animation, or none when the person asked for less motion. */
    move(part: Element | null, keyframes: Keyframe[], options: KeyframeAnimationOptions) {
        if (this.calm || !part) return Promise.resolve()
        return settle(part.animate(keyframes, options))
    }

    breathe() {
        this.breath?.cancel()
        if (this.calm) return
        this.breath = this.part("breath").animate(
            [{ transform: "none" }, { transform: "scale(1.018,.982)" }, { transform: "none" }],
            {
                duration: this.face === "sleep" || this.face === "sleepy" ? 5500 : 3400,
                iterations: Infinity,
                easing: "ease-in-out",
            },
        )
    }

    blink(ms = 170) {
        if (!["open", "sad", "wide"].includes(this.face)) return Promise.resolve()
        return Promise.all(
            this.parts("eye").map((eye) =>
                settle(
                    eye.animate(
                        [
                            { transform: "scaleY(1)" },
                            { transform: "scaleY(.08)", offset: 0.45 },
                            { transform: "scaleY(1)" },
                        ],
                        { duration: ms, easing: "ease-in-out" },
                    ),
                ),
            ),
        ).then(() => undefined)
    }

    /** Looks toward x and y, each from -1 to 1. */
    look(x = 0, y = 0) {
        const cx = Math.max(-1, Math.min(1, x))
        const cy = Math.max(-1, Math.min(1, y))
        for (const pupil of this.parts("pupil"))
            pupil.style.transform = `translate(${cx * 1.7}px,${cy * 3.4}px)`
        for (const shift of this.parts("shift"))
            shift.style.transform = `translate(${cx * 1.4}px,${cy * 1.1}px)`
    }

    setFace(face: Face) {
        const changed =
            (face === "sleep" || face === "sleepy") !==
            (this.face === "sleep" || this.face === "sleepy")
        this.face = face
        const drawn = face === "happy" || face === "sleep" ? face : "open"
        for (const one of this.host.querySelectorAll("[data-face]"))
            one.setAttribute("opacity", one.getAttribute("data-face") === drawn ? "1" : "0")
        const [a, b] = lids[face] ?? ["", ""]
        this.part("lid-a").style.transform = a
        this.part("lid-b").style.transform = b
        this.part("eyes").style.transform = face === "wide" ? "scale(1.14)" : ""
        this.part("cheeks").setAttribute("opacity", face === "happy" ? ".75" : "0")
        if (changed) this.breathe()
    }

    lean(degrees: number) {
        this.part("lean").style.transform = degrees && !this.calm ? `rotate(${degrees}deg)` : ""
    }

    /** Points the right arm at what is next, or lowers it. */
    point(on: boolean) {
        const arm = this.part("arm-r")
        arm.style.transition = "transform .4s ease"
        arm.style.transform = on && !this.calm ? "rotate(-62deg)" : ""
    }

    /** Shows the arms of the flat logo, which has none, for one gesture. */
    showArms(on: boolean) {
        for (const arm of [this.part("arm-l"), this.part("arm-r")])
            if (on) arm.removeAttribute("display")
            else arm.setAttribute("display", "none")
    }

    twitch() {
        return this.move(
            this.part("tuft"),
            [
                { transform: "rotate(0)" },
                { transform: "rotate(-14deg)", offset: 0.3 },
                { transform: "rotate(6deg)", offset: 0.6 },
                { transform: "rotate(0)" },
            ],
            { duration: 420, easing: "ease-out" },
        )
    }

    hop(height = 14, ms = 640) {
        const up = "cubic-bezier(.2,.7,.4,1)"
        const down = "cubic-bezier(.6,0,.85,.4)"
        return Promise.all([
            this.move(
                this.part("hop"),
                [
                    { transform: "translateY(0)" },
                    { transform: "translateY(0)", offset: 0.18, easing: up },
                    { transform: `translateY(${-height}px)`, offset: 0.5, easing: down },
                    { transform: "translateY(0)", offset: 0.8 },
                    { transform: "translateY(0)" },
                ],
                { duration: ms },
            ),
            this.move(
                this.part("squash"),
                [
                    { transform: "scale(1,1)" },
                    { transform: "scale(1.13,.86)", offset: 0.18 },
                    { transform: "scale(.9,1.12)", offset: 0.3 },
                    { transform: "scale(1,1)", offset: 0.5 },
                    { transform: "scale(.95,1.06)", offset: 0.76 },
                    { transform: "scale(1.15,.85)", offset: 0.84 },
                    { transform: "scale(.98,1.03)", offset: 0.93 },
                    { transform: "scale(1,1)" },
                ],
                { duration: ms },
            ),
            this.move(
                this.host.querySelector('[data-part="shadow"]'),
                [
                    { transform: "scale(1)" },
                    { transform: "scale(1.06)", offset: 0.18 },
                    { transform: "scale(.55)", opacity: 0.3, offset: 0.5 },
                    { transform: "scale(1.1)", offset: 0.82 },
                    { transform: "scale(1)" },
                ],
                { duration: ms },
            ),
            this.move(
                this.part("tuft"),
                [
                    { transform: "rotate(0)" },
                    { transform: "rotate(8deg)", offset: 0.2 },
                    { transform: "rotate(-12deg)", offset: 0.5 },
                    { transform: "rotate(14deg)", offset: 0.85 },
                    { transform: "rotate(0)" },
                ],
                { duration: ms + 120 },
            ),
        ]).then(() => undefined)
    }

    wave(times = 3) {
        const keyframes: Keyframe[] = [{ transform: "rotate(0)" }]
        for (let i = 0; i < times; i++)
            keyframes.push({ transform: "rotate(-150deg)" }, { transform: "rotate(-115deg)" })
        keyframes.push({ transform: "rotate(-150deg)" }, { transform: "rotate(0)" })
        const ms = 300 * times + 500
        void this.move(
            this.part("tuft"),
            ["0", "-10deg", "8deg", "-6deg", "0"].map((r) => ({ transform: `rotate(${r})` })),
            { duration: ms },
        )
        return this.move(this.part("arm-r"), keyframes, { duration: ms, easing: "ease-in-out" })
    }

    armsUp(ms = 900) {
        const options = { duration: ms, easing: "ease-in-out" }
        return Promise.all([
            this.move(this.part("arm-l"), armUp(1), options),
            this.move(this.part("arm-r"), armUp(-1), options),
        ]).then(() => undefined)
    }

    shrug() {
        void this.move(
            this.part("squash"),
            [
                { transform: "scale(1,1)" },
                { transform: "scale(.97,1.04)", offset: 0.35 },
                { transform: "scale(.97,1.04)", offset: 0.7 },
                { transform: "scale(1,1)" },
            ],
            { duration: 1000 },
        )
        return Promise.all([
            this.move(this.part("arm-l"), armOut(1), { duration: 1000 }),
            this.move(this.part("arm-r"), armOut(-1), { duration: 1000 }),
        ]).then(() => undefined)
    }

    droop(on: boolean) {
        const squash = this.part("squash")
        squash.style.transition = "transform .4s ease"
        squash.style.transform = on && !this.calm ? "scale(1.06,.92)" : ""
    }

    sweat() {
        return this.move(
            this.part("drop"),
            [
                { opacity: 0, transform: "translateY(0)" },
                { opacity: 1, offset: 0.2 },
                { opacity: 1, transform: "translateY(9px)", offset: 0.8 },
                { opacity: 0, transform: "translateY(12px)" },
            ],
            { duration: 1400 },
        )
    }

    /** A few floating z's while it dozes; they stop with doze(false). */
    doze(on: boolean) {
        clearInterval(this.dozing)
        if (!on || this.calm) return
        const one = () => {
            if (document.hidden || !this.host.isConnected) return
            const z = document.createElement("span")
            z.textContent = "z"
            z.className =
                "pointer-events-none absolute -top-1/10 left-3/4 leading-none font-bold text-ink-faint"
            z.style.fontSize = Math.max(8, Math.round(this.size * 0.38)) + "px"
            this.host.appendChild(z)
            void settle(
                z.animate(
                    [
                        { transform: "translate(0,0) scale(.6)", opacity: 0 },
                        { opacity: 0.9, offset: 0.2 },
                        { transform: "translate(10px,-18px) scale(1.15)", opacity: 0 },
                    ],
                    { duration: 2400 },
                ),
            ).then(() => z.remove())
        }
        one()
        this.dozing = setInterval(one, 1500)
    }

    /** Back to looking ahead, upright and open-eyed. */
    rest() {
        this.look(0, 0)
        this.lean(0)
        this.point(false)
        this.droop(false)
        this.doze(false)
        this.setFace("open")
    }

    stop() {
        this.breath?.cancel()
        clearInterval(this.dozing)
        for (const animation of this.host.getAnimations({ subtree: true })) animation.cancel()
    }
}
