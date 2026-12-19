import { useState } from "react"
import { Button, buttonVariants } from "@kam/ui"
import { Check, Copy, Download } from "@kam/ui/icons"
import { copy } from "../../../../shared/lib/copy"
import { productName } from "../../../../shared/lib/product"

/** The new recovery codes, shown once, to copy or download. */
export function RecoveryCodes({ codes, onDone }: { codes: string[]; onDone: () => void }) {
    const [copied, setCopied] = useState(false)
    const text = codes.join("\n")
    return (
        <div className="grid gap-4">
            <ol
                aria-label="Recovery codes"
                className="grid grid-cols-2 gap-x-3 gap-y-2 rounded-[10px] border bg-background p-3.5 text-center font-mono text-xs whitespace-nowrap max-[400px]:grid-cols-1"
            >
                {codes.map((code) => (
                    <li key={code}>{code}</li>
                ))}
            </ol>
            <div className="flex gap-2">
                <Button
                    variant="outline"
                    className="flex-1"
                    onClick={() =>
                        copy(text).then(
                            () => setCopied(true),
                            () => window.prompt("Copy these codes", codes.join(" ")),
                        )
                    }
                >
                    {copied ? <Check /> : <Copy />}
                    {copied ? "Copied" : "Copy"}
                </Button>
                <a
                    className={buttonVariants({ variant: "outline", className: "flex-1" })}
                    download="kam-recovery-codes.txt"
                    href={
                        "data:text/plain;charset=utf-8," +
                        encodeURIComponent(
                            `${productName} recovery codes

` +
                                text +
                                "\n",
                        )
                    }
                >
                    <Download /> Download
                </a>
            </div>
            <Button onClick={onDone}>I saved them</Button>
        </div>
    )
}
