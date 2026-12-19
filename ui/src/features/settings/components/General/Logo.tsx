import { useState } from "react"
import { Button } from "@kam/ui"
import { removeLogoOptions, uploadLogoOptions } from "../../../../shared/api/hooks/settings"
import { AppMark } from "../../../../shared/components/AppMark"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { logoChanged } from "../../../../shared/lib/logo"
import { productName } from "../../../../shared/lib/product"
import { useChange, useChanges } from "../../hooks/useSettings"

/** The workspace's logo, which takes the place of the product's icon everywhere: the sidebar, the sign-in pages, the
 * tab and the installed app. */
export function Logo() {
    const [shown, setShown] = useState<Error | null>(null)
    const show = () => logoChanged().catch(setShown)
    const upload = useChange(uploadLogoOptions(), show)
    const remove = useChange(removeLogoOptions(), show)
    const changes = useChanges([upload, remove])
    return (
        <div className="mb-5 grid max-w-md gap-2">
            <span>Logo</span>
            <div className="flex items-center gap-3">
                <AppMark size={48} className="rounded-md border" />
                <label className="cursor-pointer">
                    <span className="sr-only">Upload a logo</span>
                    <input
                        type="file"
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
            <p className="text-xs text-muted">
                PNG or JPEG, at least 192 pixels on its longer side. A square picture fits best.
            </p>
            <ErrorText error={changes.error ?? shown} />
        </div>
    )
}
