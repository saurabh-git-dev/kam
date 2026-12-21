import type { ShowSetupAnswer } from "@kam/api"
import { Button } from "@kam/ui"
import { timeText } from "../../../shared/lib/dates"
import { productName } from "../../../shared/lib/product"
import { AuthPage } from "../../sign-in/AuthPage"

export function Welcome({
    setup,
    onStart,
    onRestore,
}: {
    setup: ShowSetupAnswer
    onStart: () => void
    onRestore: () => void
}) {
    return (
        <AuthPage
            title={setup.fresh ? `Welcome to ${productName}` : `Set up this ${productName}`}
            about={
                setup.fresh
                    ? "A few short steps, and your team can start."
                    : "Nobody can sign in as Root. Make a new account with that role."
            }
        >
            <div className="grid gap-2">
                <Button size="lg" className="w-full" onClick={onStart}>
                    {setup.fresh ? "Start new" : "Create an account"}
                </Button>
                <Button variant="outline" size="lg" className="w-full" onClick={onRestore}>
                    Restore from a backup
                </Button>
            </div>
            {setup.openUntil && (
                <p className="text-center text-xs text-muted-foreground">
                    Setup is open until {timeText(setup.openUntil)}. After that, restart{" "}
                    {productName} to open it again.
                </p>
            )}
        </AuthPage>
    )
}
