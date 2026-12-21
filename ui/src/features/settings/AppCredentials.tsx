import type { AppSecret } from "@kam/api"
import { Button } from "@kam/ui"
import { CopyField, Given } from "./components/Kit/Inputs"
import { confirm } from "../../shared/lib/confirm"
import { productName } from "../../shared/lib/product"

export type Made = AppSecret

export function Credentials({ made }: { made: Made }) {
    return (
        <Given>
            <CopyField label="Client ID" value={made.id} />
            {made.secret && (
                <>
                    <CopyField label="Client secret" value={made.secret} />
                    <p>
                        {productName} shows the secret only now. Keep it where the app reads its
                        secrets.
                    </p>
                </>
            )}
            <CopyField label={`${productName} address`} value={location.origin} />
        </Given>
    )
}

export function AppSecrets({
    name,
    disabled,
    onRenew,
}: {
    name: string
    disabled: boolean
    onRenew: (now: boolean) => void
}) {
    return (
        <>
            <Button
                type="button"
                variant="outline"
                disabled={disabled}
                onClick={() => onRenew(false)}
            >
                New secret
            </Button>
            <Button
                type="button"
                variant="outline"
                disabled={disabled}
                onClick={() =>
                    confirm(
                        {
                            title: "Stop the old secret now?",
                            about: name + " gets no access until it has the new one.",
                            action: "Stop it",
                            danger: true,
                        },
                        () => onRenew(true),
                    )
                }
            >
                New secret, stop the old one
            </Button>
        </>
    )
}
