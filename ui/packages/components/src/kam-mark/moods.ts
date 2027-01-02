import { confetti } from "./confetti"
import { wait, type Critter } from "./critter"

// The lively mark's named moods: each plays once, under two seconds, and ends still. Where the mark stands and when
// is the app's business; a mood only knows the mark and, for confetti, the box that holds it.

export type Scene = {
    /** The card the confetti stays inside. */
    box?: HTMLElement | null
    /** Where to look, each from -1 to 1. */
    toward?: { x: number; y: number }
}

const moods = {
    /** The sidebar logo glances down toward Inbox, flicks its ear and blinks. */
    glance: async (c: Critter, scene: Scene) => {
        c.look(scene.toward?.x ?? -0.1, scene.toward?.y ?? 1)
        await wait(250)
        void c.twitch()
        await wait(200)
        await c.blink()
        await wait(650)
        c.look(0, 0)
    },
    /** Peeks up, nods and waves once: Pilot's reply has come. */
    nod: async (c: Critter) => {
        c.setFace("wide")
        c.look(0.6, 0.5)
        await c.hop(16, 460)
        c.setFace("open")
        c.look(0, 0)
        await c.wave(1)
        await c.blink()
    },
    /** Happy eyes and one hop: an item is done. */
    done: async (c: Critter) => {
        c.setFace("happy")
        await c.hop(22, 480)
        await wait(250)
        c.setFace("open")
    },
    /** Arms up, a hop and a little confetti inside the card: a whole cycle is done. */
    celebrate: async (c: Critter, scene: Scene) => {
        c.setFace("happy")
        if (scene.box) confetti(c, 14, 0.6, scene.box)
        void c.armsUp(900)
        await c.hop(24, 700)
        await wait(300)
        c.setFace("open")
    },
    /** A step of the first-run checklist is done. */
    step: async (c: Critter, scene: Scene) => {
        c.point(false)
        c.lean(0)
        c.setFace("happy")
        if (scene.box) confetti(c, 9, 0.5, scene.box)
        void c.armsUp(800)
        await c.hop(22, 640)
        c.setFace("open")
    },
    /** Sad lids, a sweat drop and a droop: something did not save. */
    sad: async (c: Critter) => {
        c.setFace("sad")
        c.look(0, 0.8)
        c.droop(true)
        void c.sweat()
        await wait(800)
        c.look(0, 0)
        await c.shrug()
        c.droop(false)
        c.setFace("open")
        await wait(150)
    },
    /** Dozing in an empty inbox: wakes with a stretch, then dozes again. */
    wake: async (c: Critter) => {
        c.doze(false)
        c.setFace("wide")
        await c.hop(14, 460)
        c.setFace("open")
        await c.blink()
        await c.armsUp(900)
        c.setFace("happy")
        await wait(700)
        c.setFace("sleepy")
        await wait(500)
        c.doze(true)
    },
    /** Looks left, right, then shrugs: nothing matched. */
    shrug: async (c: Critter) => {
        c.look(-1, 0)
        await wait(420)
        c.look(1, 0)
        await wait(420)
        c.look(0, 0)
        await c.blink()
        c.setFace("sad")
        await c.shrug()
        c.setFace("open")
    },
    /** Looks at what to do next, such as New item, and blinks. */
    lookAt: async (c: Critter, scene: Scene) => {
        c.look(scene.toward?.x ?? 0.5, scene.toward?.y ?? 1)
        c.lean(5)
        await wait(500)
        await c.blink()
        void c.twitch()
        await wait(600)
        c.lean(0)
        c.look(0, 0)
    },
    /** One wave with happy eyes: the sign-in page, or a welcome back. */
    wave: async (c: Critter, scene: Scene & { times?: number }) => {
        c.setFace("happy")
        await c.wave(scene.times ?? 2)
        c.setFace("open")
    },
    /** The sidebar logo lifts an arm once: the first visit after a week or more away. */
    welcome: async (c: Critter) => {
        c.showArms(true)
        c.setFace("happy")
        await c.wave(1)
        c.setFace("open")
        c.showArms(false)
    },
    /** Looks around and shrugs: this page isn't here. */
    lost: async (c: Critter) => {
        c.look(-1, 0)
        await wait(400)
        c.look(1, 0)
        await wait(400)
        c.look(0, 0)
        c.setFace("sad")
        await c.shrug()
        c.setFace("open")
    },
    /** Peeks over a corner, looks at the sheet, blinks. */
    peek: async (c: Critter) => {
        c.look(-0.6, 0.6)
        await wait(420)
        await c.blink()
        await wait(350)
        c.look(0, 0)
    },
    /** Squints at light, widens its eyes in the dark, one blink. */
    squint: async (c: Critter) => {
        c.setFace("squint")
        await wait(500)
        await c.blink()
        c.setFace("open")
    },
    widen: async (c: Critter) => {
        c.setFace("wide")
        await wait(500)
        await c.blink()
        c.setFace("open")
    },
    /** One happy hop: the last inbox entry is cleared. */
    hop: async (c: Critter) => {
        c.setFace("happy")
        await c.hop(16, 560)
        await wait(300)
        c.setFace("open")
    },
}

export type MoodName = keyof typeof moods

export function playMood(c: Critter, mood: MoodName, scene: Scene = {}) {
    return moods[mood](c, scene)
}
