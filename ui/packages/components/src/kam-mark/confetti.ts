import { settle, type Critter } from "./critter"

/** A pinch of confetti from the mark, drawn inside `into` so that its edges cut it off. */
export function confetti(c: Critter, count: number, scale: number, into: HTMLElement) {
    if (c.calm) return
    const colours = ["mark", "mark-cheek", "mark-sun", "mark-mint", "mark-light", "mark-coral"]
    const from = c.host.getBoundingClientRect()
    const box = into.getBoundingClientRect()
    for (let i = 0; i < count; i++) {
        const bit = document.createElement("span")
        const side = Math.max(3, 7 * scale * 1.3) + "px"
        Object.assign(bit.style, {
            position: "absolute",
            pointerEvents: "none",
            width: side,
            height: side,
            borderRadius: i % 3 === 0 ? "50%" : "2px",
            background: `var(--k-${colours[i % colours.length]})`,
            left: from.left - box.left + from.width / 2 + "px",
            top: from.top - box.top + from.height * 0.3 + "px",
        })
        into.appendChild(bit)
        const angle = -Math.PI / 2 + (Math.random() - 0.5) * 2.4
        const speed = (50 + Math.random() * 60) * scale
        const x = Math.cos(angle) * speed
        const y = Math.sin(angle) * speed
        void settle(
            bit.animate(
                [
                    { transform: "translate(0,0) rotate(0) scale(.4)", opacity: 1 },
                    {
                        transform: `translate(${x}px,${y}px) rotate(${Math.random() * 360}deg) scale(1)`,
                        opacity: 1,
                        offset: 0.45,
                    },
                    {
                        transform: `translate(${x * 1.2}px,${y + 90 * scale}px) rotate(${Math.random() * 720}deg) scale(.8)`,
                        opacity: 0,
                    },
                ],
                { duration: 1100 + Math.random() * 400, easing: "cubic-bezier(.2,.6,.4,1)" },
            ),
        ).then(() => bit.remove())
    }
}
