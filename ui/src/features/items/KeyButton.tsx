import { Copied, useCopied } from "../../shared/components/Loading"
import { copy } from "../../shared/lib/copy"
import { cn } from "@kam/ui"

export function KeyButton({ itemKey, className }: { itemKey: string; className?: string }) {
    const [copied, setCopied] = useCopied()
    return (
        <button
            type="button"
            className={cn(
                "relative cursor-copy rounded-sm px-0.5 font-[550] hover:bg-primary/10",
                className,
            )}
            title={"Copy " + itemKey}
            aria-label={"Copy " + itemKey}
            onClick={async () => {
                try {
                    await copy(itemKey)
                    setCopied()
                } catch {
                    window.prompt("Copy this ID", itemKey)
                }
            }}
        >
            {itemKey}
            <Copied show={copied} text={"Copied " + itemKey} />
        </button>
    )
}
