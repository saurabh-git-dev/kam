import { Check, Copy } from "@kam/ui/icons"
import { Copied, useCopied } from "../../components/Loading"
import { copy } from "../../lib/copy"
import { highlighted } from "../highlight"

export function CodeBlock({ body, language }: { body: string; language?: string }) {
    const [copied, setCopied] = useCopied()
    // Not a Tailwind class: the editor's code blocks read the language from it when the block is pasted.
    const languageClass = language ? "language-" + language : undefined
    return (
        <div className="code-block">
            <div>
                <span>{language || "Code"}</span>
                <button
                    type="button"
                    aria-label="Copy code"
                    onClick={async (e) => {
                        const block = e.currentTarget.parentElement?.nextElementSibling
                        try {
                            await copy(body)
                            setCopied()
                        } catch {
                            if (block) window.getSelection()?.selectAllChildren(block)
                        }
                    }}
                >
                    {copied ? <Check size={14} /> : <Copy size={14} />}
                    <Copied show={copied} />
                </button>
            </div>
            <pre>
                <code className={languageClass}>{highlighted(body, language)}</code>
            </pre>
        </div>
    )
}
