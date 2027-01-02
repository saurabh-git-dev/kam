import type { Connection } from "@kam/api"
import { Bot, Key, KeyRound, LockOpen, LogIn } from "@kam/ui/icons"
import { useId, type ReactNode } from "react"
import { PickField } from "../../../../shared/components/PickField"
import { signInLines, signIns, signInSteps } from "./signIns"

type SignIn = Connection["signIn"]

const icons: Record<SignIn, ReactNode> = {
    personal: <LogIn />,
    own_key: <KeyRound />,
    key: <Key />,
    app: <Bot />,
    none: <LockOpen />,
}

const options = (Object.keys(signIns) as SignIn[]).map((one) => ({
    value: one,
    label: signIns[one][0],
    icon: icons[one],
    description: signInLines[one],
}))

/**
 * How Pilot signs in to a service: a picker whose rows say in one line what each way does, and under it what the
 * chosen way means and what to do next. The choice goes into the form as signIn.
 */
export function SignInField({ value, change }: { value: SignIn; change: (next: SignIn) => void }) {
    const id = useId()
    return (
        <div className="grid gap-1.5">
            <label htmlFor={id} className="text-sm font-medium text-ink-soft">
                How Pilot signs in
            </label>
            <PickField
                id={id}
                name="signIn"
                label="How Pilot signs in"
                options={options}
                value={value}
                onChange={(next) => change(next as SignIn)}
            />
            <p className="text-xs text-ink-faint">
                {signIns[value][1]} {signInSteps[value]}
            </p>
        </div>
    )
}
