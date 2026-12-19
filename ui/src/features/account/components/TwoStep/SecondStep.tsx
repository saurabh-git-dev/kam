import { useState } from "react"
import { signingInSteps } from "../../../../shared/api/hooks/auth"
import { AuthPage, quiet } from "../../../sign-in/AuthPage"
import type { Next } from "../../../sign-in/SignIn"
import { Add } from "./Add"
import { Prove } from "./Prove"
import { RecoveryCodes } from "./RecoveryCodes"
import { aboutRecovery, titles, ways, type StepKind } from "./ways"

// What comes after the right password: a second step, or setting one up first when that is required.
export function SecondStep({
    next,
    onBack,
    onDone,
}: {
    next: NonNullable<Next>
    onBack: () => void
    onDone: () => void | Promise<unknown>
}) {
    const [kind, setKind] = useState<StepKind | null>(
        next.methods.length === 1 ? next.methods[0] : null,
    )
    const [recovery, setRecovery] = useState<string[]>()
    const back = (
        <button type="button" className={quiet} onClick={onBack}>
            Back to sign in
        </button>
    )
    if (recovery)
        return (
            <AuthPage title="Save your recovery codes" about={aboutRecovery}>
                <RecoveryCodes codes={recovery} onDone={() => void onDone()} />
            </AuthPage>
        )
    if (next.next === "code")
        return (
            <AuthPage title="Confirm that it is you">
                <Prove
                    methods={next.methods}
                    address={next.address}
                    paths={signingInSteps}
                    onDone={onDone}
                />
                {back}
            </AuthPage>
        )
    if (!kind)
        return (
            <AuthPage
                title="Add a second step"
                about="This account needs more than a password. Choose one. You can add others later."
            >
                <div className="grid gap-2">
                    {next.methods.map((one) => (
                        <WayButton key={one} kind={one} onClick={() => setKind(one)} />
                    ))}
                </div>
                {back}
            </AuthPage>
        )
    return (
        <AuthPage
            title={next.methods.length === 1 ? "Add a second step" : titles[kind]}
            about={
                kind === "app"
                    ? "This account needs a code from your phone as well. Scan this with an authenticator app, then enter the code it shows."
                    : ways[kind].about
            }
        >
            <Add
                kind={kind}
                address={next.address}
                paths={signingInSteps}
                onDone={(codes) => (codes.length ? setRecovery(codes) : onDone())}
            />
            {next.methods.length > 1 && (
                <button type="button" className={quiet} onClick={() => setKind(null)}>
                    Choose another one
                </button>
            )}
            {back}
        </AuthPage>
    )
}

function WayButton({ kind, onClick }: { kind: StepKind; onClick: () => void }) {
    const { name, about, Icon } = ways[kind]
    return (
        <button
            type="button"
            className="flex w-full items-center gap-3 rounded-[10px] border px-3.5 py-3 text-left hover:bg-muted"
            onClick={onClick}
        >
            <Icon size={18} className="shrink-0 text-accent" />
            <span className="grid">
                <strong>{name}</strong>
                <small className="text-muted-foreground">{about}</small>
            </span>
        </button>
    )
}
