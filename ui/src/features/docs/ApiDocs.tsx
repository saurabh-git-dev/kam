import { useEffect } from "react"
import { ApiReferenceReact } from "@scalar/api-reference-react"
import scalarStyles from "@scalar/api-reference-react/style.css?inline"
import { openCommandMenu } from "../../shared/components/CommandMenu"
import { useDark } from "../../shared/lib/theme"
import { scalarConfig } from "./scalarConfig"

// Scalar's styles are only on the page while the reference is open: some of its rules are not under its own class.
function useScalarStyles() {
    useEffect(() => {
        const style = document.createElement("style")
        style.dataset.kam = "api-docs"
        style.textContent = scalarStyles
        document.head.append(style)
        return () => {
            style.remove()
            // Scalar adds the styles of its toasts itself, and leaves them.
            document.querySelectorAll("style[data-scalar-toasts]").forEach((one) => one.remove())
            document.body.classList.remove("dark-mode", "light-mode")
        }
    }, [])
}

// Ctrl+K stays kam's command menu. Scalar listens for it on window too, and its search cannot be given no key, so
// the key is caught before it reaches either, and the menu opened directly.
function useKamCommandKey() {
    useEffect(() => {
        function catchKey(event: KeyboardEvent) {
            if (
                !(event.ctrlKey || event.metaKey) ||
                event.altKey ||
                event.key.toLowerCase() !== "k"
            )
                return
            event.preventDefault()
            event.stopPropagation()
            if (!event.repeat && !document.querySelector("dialog[open]")) openCommandMenu()
        }
        window.addEventListener("keydown", catchKey, true)
        return () => window.removeEventListener("keydown", catchKey, true)
    }, [])
}

/** The API of this kam, as its routes declare it (ATL-225): every address, what it reads and what it answers. */
export default function ApiDocs() {
    useScalarStyles()
    useKamCommandKey()
    const dark = useDark()
    return (
        <div className="min-h-0 flex-1 overflow-auto">
            <ApiReferenceReact
                key={dark ? "dark" : "light"}
                configuration={scalarConfig(window.location.origin, dark)}
            />
            <p className="px-6 py-4 text-sm text-muted">
                The problems it can answer are explained at{" "}
                <a className="text-accent hover:underline" href="/docs/problems">
                    /docs/problems
                </a>
                .
            </p>
        </div>
    )
}
