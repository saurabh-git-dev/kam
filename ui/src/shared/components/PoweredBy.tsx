import { useQuery } from "@tanstack/react-query"
import { signInOptionsOptions } from "../api/hooks/auth"
import { productName, productSite } from "../lib/product"
import { KamWordmark } from "./KamMarks"

export function PoweredBy({ className = "" }: { className?: string }) {
    // The version never changes while the page is open, and the line is fine without it.
    const { data } = useQuery({ ...signInOptionsOptions(), staleTime: Infinity })
    const version = data?.version
    return (
        <p className={"flex items-center gap-1 text-xs text-ink-faint " + className}>
            Powered by{" "}
            <a
                href={productSite}
                target="_blank"
                rel="noreferrer"
                className="inline-flex rounded-sm text-ink-soft focus-ring hover:text-ink"
            >
                <KamWordmark size={14} aria-hidden />
                <span className="sr-only">{productName}</span>
            </a>
            {version && version !== "dev" && <span className="tabular-nums"> v{version}</span>}
        </p>
    )
}
