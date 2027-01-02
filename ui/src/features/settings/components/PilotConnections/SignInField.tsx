import type { Connection } from "@kam/api"
import { IconButton, Popover, PopoverContent, PopoverTrigger } from "@kam/ui"
import { Bot, Info, Key, KeyRound, LockOpen, LogIn } from "@kam/ui/icons"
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
 * How Pilot signs in to a service: a picker whose rows say what each way does, one line about the chosen way under it,
 * and an info button with the whole explanation. The choice goes into the form as signIn.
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
            <div className="flex items-center gap-1 text-xs text-ink-faint">
                <span>{signInLines[value]}</span>
                <Popover>
                    <PopoverTrigger
                        render={
                            <IconButton
                                type="button"
                                variant="ghost"
                                size="xs"
                                label={`About ${signIns[value][0]}`}
                            />
                        }
                    >
                        <Info />
                    </PopoverTrigger>
                    <PopoverContent align="start" className="grid w-80 gap-2 text-sm">
                        <p className="font-medium text-ink">{signIns[value][0]}</p>
                        <p className="text-ink-soft">{signIns[value][1]}</p>
                        <p className="text-ink-soft">{signInSteps[value]}</p>
                    </PopoverContent>
                </Popover>
            </div>
        </div>
    )
}
