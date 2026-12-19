import type { CodeInput } from "@kam/api"
import { useId, type ReactNode } from "react"
import { useMutation, useQuery } from "@tanstack/react-query"
import { stepSetupOptions, type SecondSteps } from "../../../../shared/api/hooks/auth"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { LoadingRows } from "../../../../shared/components/Loading"
import { AuthForm } from "../../../sign-in/AuthPage"
import { createPasskey, passkeysHere, type CreateOptions } from "../../passkey"
import { CodeField } from "./CodeField"
import { EmailCode } from "./EmailCode"
import { ScanCode } from "./ScanCode"
import type { StepKind } from "./ways"

type Done = (recovery: string[]) => void | Promise<unknown>

/** Adds one new second step. The answer has recovery codes when it was the first one. */
export function Add({
    kind,
    address,
    paths,
    onDone,
}: {
    kind: StepKind
    address: string
    paths: SecondSteps
    onDone: Done
}) {
    const confirm = useMutation({
        mutationFn: ({ code }: Record<string, string>) =>
            paths.confirm({ kind: kind as CodeInput["kind"], code }),
        onSuccess: (answer) => onDone(answer.recovery),
        gcTime: 0,
    })
    if (kind === "passkey") return <AddPasskey paths={paths} onDone={onDone} />
    const code = (
        <AuthForm
            action="Confirm"
            busy={confirm.isPending}
            error={confirm.error?.message}
            onSubmit={confirm.mutate}
        >
            <CodeField way={kind} />
        </AuthForm>
    )
    if (kind === "email")
        return (
            <EmailCode paths={paths} address={address}>
                {code}
            </EmailCode>
        )
    return <AddApp paths={paths}>{code}</AddApp>
}

function AddApp({ paths, children }: { paths: SecondSteps; children: ReactNode }) {
    const secret = useQuery({ ...stepSetupOptions(paths), staleTime: Infinity, gcTime: 0 })
    return (
        <>
            <ErrorText error={secret.error} />
            {secret.isPending && <LoadingRows label="Preparing the code" rows={3} />}
            {secret.data && (
                <>
                    <ScanCode secret={secret.data} />
                    {children}
                </>
            )}
        </>
    )
}

function AddPasskey({ paths, onDone }: { paths: SecondSteps; onDone: Done }) {
    const id = useId()
    const passkey = useMutation({
        mutationFn: async ({ name }: Record<string, string>) =>
            paths.addPasskey({
                name,
                credential: await createPasskey((await paths.offerPasskey()) as CreateOptions),
            }),
        onSuccess: (answer) => onDone(answer.recovery),
        gcTime: 0,
    })
    if (!passkeysHere())
        return <p>This browser has no passkeys. Use another browser, or another second step.</p>
    return (
        <AuthForm
            action={passkey.isPending ? "Waiting for your device…" : "Add passkey"}
            busy={passkey.isPending}
            error={passkey.error?.message}
            onSubmit={passkey.mutate}
        >
            <div>
                <label htmlFor={id}>Name</label>
                <input
                    id={id}
                    name="name"
                    maxLength={60}
                    placeholder="Work laptop"
                    aria-describedby={id + "-about"}
                    required
                    autoFocus
                />
                <small id={id + "-about"} className="font-normal text-muted">
                    So you know later which one it is.
                </small>
            </div>
        </AuthForm>
    )
}
