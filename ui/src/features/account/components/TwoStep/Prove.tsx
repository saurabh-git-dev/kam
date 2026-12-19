import type { CodeInput } from "@kam/api"
import { useState } from "react"
import { useMutation } from "@tanstack/react-query"
import { Button, Spinner } from "@kam/ui"
import { KeyRound } from "@kam/ui/icons"
import type { SecondSteps } from "../../../../shared/api/hooks/auth"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { AuthForm, quiet } from "../../../sign-in/AuthPage"
import { signWithPasskey, type UseOptions } from "../../passkey"
import { CodeField } from "./CodeField"
import { EmailCode } from "./EmailCode"
import { ways, type StepKind, type Way } from "./ways"

/** Asks for a second step that someone has, with the others and a recovery code as ways out. */
export function Prove({
    methods,
    address,
    paths,
    onDone,
}: {
    methods: StepKind[]
    address: string
    paths: SecondSteps
    onDone: () => void | Promise<unknown>
}) {
    const [way, setWay] = useState<Way>(methods[0])
    const check = useMutation({
        mutationFn: ({ code }: Record<string, string>) =>
            paths.check({ kind: way as CodeInput["kind"], code }),
        onSuccess: onDone,
    })
    const passkey = useMutation({
        mutationFn: async () =>
            paths.sendPasskey({
                credential: await signWithPasskey((await paths.askPasskey()) as UseOptions),
            }),
        onSuccess: onDone,
    })
    const others = [...methods, "recovery" as const].filter((one) => one !== way)
    const code = (
        <AuthForm
            key={way}
            action="Continue"
            busy={check.isPending}
            error={check.error?.message}
            onSubmit={check.mutate}
        >
            <CodeField way={way} />
        </AuthForm>
    )
    let asked = code
    if (way === "email")
        asked = (
            <EmailCode paths={paths} address={address}>
                {code}
            </EmailCode>
        )
    if (way === "passkey")
        asked = (
            <>
                <ErrorText error={passkey.error} />
                <Button
                    size="lg"
                    className="w-full"
                    autoFocus
                    disabled={passkey.isPending}
                    onClick={() => passkey.mutate()}
                >
                    {passkey.isPending ? <Spinner className="size-4" /> : <KeyRound />}
                    {passkey.isPending ? "Waiting for your device…" : "Use your passkey"}
                </Button>
            </>
        )
    return (
        <div className="grid gap-4">
            {asked}
            <div className="grid gap-2 border-t pt-4">
                {others.map((one) => (
                    <button
                        key={one}
                        type="button"
                        className={quiet}
                        onClick={() => {
                            check.reset()
                            passkey.reset()
                            setWay(one)
                        }}
                    >
                        {one === "recovery" ? "Use a recovery code" : ways[one].use}
                    </button>
                ))}
            </div>
        </div>
    )
}
