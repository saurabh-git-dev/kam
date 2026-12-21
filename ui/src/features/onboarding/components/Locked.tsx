import { Button } from "@kam/ui"
import { productName } from "../../../shared/lib/product"
import { AuthPage } from "../../sign-in/AuthPage"

export function Locked({ fresh, onCheck }: { fresh: boolean; onCheck: () => void }) {
    return (
        <AuthPage
            title="Setup is locked"
            about={
                fresh
                    ? `To keep strangers out, a new ${productName} can be set up only in the first 30 minutes after it starts. That time is over.`
                    : `This ${productName} has accounts, but nobody can sign in as Root.`
            }
        >
            <p>
                Restart {productName} on your server.{" "}
                {fresh
                    ? "Setup then opens again for 30 minutes."
                    : "It then writes a setup code to its log, and this page asks for it."}
            </p>
            <Button size="lg" className="w-full" onClick={onCheck}>
                Check again
            </Button>
        </AuthPage>
    )
}
