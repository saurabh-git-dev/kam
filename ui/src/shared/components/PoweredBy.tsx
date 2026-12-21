import { productName, productSite } from "../lib/product"

export function PoweredBy({ className = "" }: { className?: string }) {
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
        </p>
    )
}
