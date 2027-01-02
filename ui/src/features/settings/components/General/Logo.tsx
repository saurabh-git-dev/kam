import { useState } from "react"
import { Button, buttonVariants, cn } from "@kam/ui"
import { removeLogoOptions, uploadLogoOptions } from "../../../../shared/api/hooks/settings"
import { AppMark } from "../../../../shared/components/AppMark"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { logoChanged } from "../../../../shared/lib/logo"
import { productName } from "../../../../shared/lib/product"
import { useSettingsChange, useChangeGroup } from "../../hooks/useSettingsChange"

export function Logo({ className = "mb-5 max-w-md" }: { className?: string }) {
    const [shown, setShown] = useState<Error | null>(null)
    const show = () => logoChanged().catch(setShown)
    const upload = useSettingsChange(uploadLogoOptions(), show)
    const remove = useSettingsChange(removeLogoOptions(), show)
    const changes = useChangeGroup([upload, remove])
    return (
        <div className={cn("grid gap-2", className)}>
            <span>Logo</span>
            <div className="flex items-center gap-3">
                <AppMark size={48} className="rounded-md border" />
                <label
                    className={cn(
                        buttonVariants({ variant: "outline" }),
                        "relative cursor-pointer has-focus-visible:ring-2 has-focus-visible:ring-primary",
                    )}
                >
                    Upload a logo
                    <input
                        type="file"
                        className="sr-only"
                        accept="image/png,image/jpeg"
                        disabled={changes.isPending}
                        onChange={(event) => {
                            const file = event.target.files?.[0]
                            event.target.value = ""
                            if (file) changes.run(upload, file)
                        }}
                    />
                </label>
                <Button
                    variant="ghost"
                    disabled={changes.isPending}
                    onClick={() => changes.run(remove, undefined)}
                >
                    Use {productName}’s
                </Button>
            </div>
            <p className="text-xs text-ink-faint">
                PNG or JPEG, at least 192 pixels on its longer side. A square picture fits best.
            </p>
            <ErrorText error={changes.error ?? shown} />
        </div>
    )
}
