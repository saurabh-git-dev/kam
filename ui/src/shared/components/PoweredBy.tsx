import { useQuery } from "@tanstack/react-query"
import { signInOptionsOptions } from "../api/hooks/auth"
import { productName, productSite } from "../lib/product"

export function PoweredBy({ className = "" }: { className?: string }) {
    // The version never changes while the page is open, and the line is fine without it.
    const { data } = useQuery({ ...signInOptionsOptions(), staleTime: Infinity })
    const version = data?.version
    return (
        <p className={"text-xs text-muted " + className}>
            Powered by{" "}
            <a
                href={productSite}
                target="_blank"
                rel="noreferrer"
                className="underline hover:text-foreground"
            >
                {productName}
            </a>
            {version && version !== "dev" && <> - v{version}</>}
        </p>
    )
}
