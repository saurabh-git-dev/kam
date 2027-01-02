import { performance } from "node:perf_hooks"
import { ReadableStream, TextDecoderStream } from "node:stream/web"
import { cleanup } from "@testing-library/react"
import { afterEach } from "vitest"

// What browsers have and the window of jsdom does not, or only in part, when it is the global object (vmThreads).
Object.defineProperties(globalThis, {
    performance: { value: performance, configurable: true, writable: true },
    ReadableStream: { value: ReadableStream, configurable: true, writable: true },
    TextDecoderStream: { value: TextDecoderStream, configurable: true, writable: true },
})

// jsdom lays nothing out, so it has no scrollIntoView, which the Picker and the Menu call for their active row.
if (typeof Element !== "undefined") Element.prototype.scrollIntoView = () => {}

// Nor does it resize anything, so it has no ResizeObserver, which a dialog uses to fit its frame to the screen.
globalThis.ResizeObserver ??= class {
    observe() {}
    unobserve() {}
    disconnect() {}
}

afterEach(() => cleanup())

// The server's mark that a session may be there. Without it the app would not ask who is signed in.
if (typeof document !== "undefined") document.cookie = "kam_signed_in=1; path=/"
