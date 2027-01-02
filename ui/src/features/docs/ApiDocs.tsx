import { useEffect } from "react"
import { ApiReferenceReact } from "@scalar/api-reference-react"
import scalarStyles from "@scalar/api-reference-react/style.css?inline"
import { openCommandMenu } from "../../shared/components/CommandMenu"
import { useShortcuts } from "../../shared/keyboard/useShortcuts"
import { useDark } from "../../shared/lib/theme"
import { scalarConfig } from "./scalarConfig"

// Long paths end with an ellipsis instead of being cut mid-word or wrapped over three lines; the full path is in a
// tooltip.
const pathTexts =
    'a.endpoint > span.endpoint-path, .scalar-sidebar-button > [class~="group/button-label"]'
const kamStyles = `
.endpoint { min-width: 0 }
${pathTexts} {
    display: block; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap
}
.scalar-sidebar-button wbr { display: none }
`

// Scalar draws its paths after the page opens and again as it scrolls, so the tooltips are set as they appear. Its
// example auth value looked like a real session token, so the field shows none.
function useScalarTweaks() {
    useEffect(() => {
        const name = () => {
            document.querySelectorAll<HTMLElement>(pathTexts).forEach((one) => {
                if (!one.title) one.title = one.textContent
            })
            document.querySelectorAll<HTMLInputElement>(".scalar-password-input").forEach((one) => {
                if (one.placeholder) one.placeholder = ""
            })
        }
        const watch = new MutationObserver(name)
        watch.observe(document.body, { childList: true, subtree: true })
        return () => watch.disconnect()
    }, [])
}

// Scalar's styles are only on the page while the reference is open: some of its rules are not under its own class.
function useScalarStyles() {
    useEffect(() => {
        const style = document.createElement("style")
        style.dataset.kam = "api-docs"
        style.textContent = scalarStyles + kamStyles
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
    useShortcuts({ "command-menu": openCommandMenu }, { first: true })
}

export default function ApiDocs() {
    useScalarStyles()
    useScalarTweaks()
    useKamCommandKey()
    const dark = useDark()
    return (
        <div className="min-h-0 flex-1 overflow-auto">
            <ApiReferenceReact
                key={dark ? "dark" : "light"}
                configuration={scalarConfig(window.location.origin, dark)}
            />
            <p className="px-6 py-4 text-sm text-ink-faint">
                The problems it can answer are explained at{" "}
                <a className="text-primary-text hover:underline" href="/docs/problems">
                    /docs/problems
                </a>
                .
            </p>
        </div>
    )
}
