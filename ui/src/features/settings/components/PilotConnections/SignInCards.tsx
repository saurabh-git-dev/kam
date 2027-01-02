import type { Connection } from "@kam/api"
import { RadioCard, RadioGroup } from "@kam/ui"
import { Bot, Key, KeyRound, LockOpen, LogIn } from "@kam/ui/icons"
import { useId, type ReactNode } from "react"
import { signIns } from "./signIns"

type SignIn = Connection["signIn"]

const icons: Record<SignIn, ReactNode> = {
    personal: <LogIn />,
    own_key: <KeyRound />,
    key: <Key />,
    app: <Bot />,
    none: <LockOpen />,
}

/** How Pilot signs in to a service, as cards to choose from. The choice goes into the form as signIn. */
export function SignInCards({ value, change }: { value: SignIn; change: (next: SignIn) => void }) {
    const id = useId()
    return (
        <div className="grid gap-1.5">
            <span id={id} className="text-sm font-medium text-ink-soft">
                How Pilot signs in
            </span>
            <RadioGroup
                aria-labelledby={id}
                value={value}
                onValueChange={(next) => change(next as SignIn)}
                className="grid-cols-1 sm:grid-cols-2"
            >
                {(Object.keys(signIns) as SignIn[]).map((one) => (
                    <RadioCard
                        key={one}
                        value={one}
                        icon={icons[one]}
                        label={signIns[one][0]}
                        hint={signIns[one][1]}
                    />
                ))}
            </RadioGroup>
            <input type="hidden" name="signIn" value={value} />
        </div>
    )
}
