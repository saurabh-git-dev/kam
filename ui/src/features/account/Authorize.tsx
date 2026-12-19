import type { ApproveAppInput } from "@kam/api"
import { useState, type ReactNode } from "react"
import { useMutation, useQuery } from "@tanstack/react-query"
import { Button, Spinner } from "@kam/ui"
import { ErrorText } from "../../shared/components/ErrorText"
import { LoadingRows } from "../../shared/components/Loading"
import { readRights, RightsPicker } from "../settings/AppRights"
import { AuthPage, bigLink } from "../sign-in/AuthPage"
import { Refused } from "../../shared/lib/request"
import {
    approveAppOptions,
    showAuthorizationOptions,
    showMeOptions,
} from "../../shared/api/hooks/auth"
import { productName } from "../../shared/lib/product"

// An app opens this page to ask for access. The server checks everything again when the person answers.
export function Authorize({ signIn }: { signIn: ReactNode }) {
    const query = location.search.slice(1)
    const [ticked, setTicked] = useState<string[]>()
    const me = useQuery(showMeOptions())
    const asked = useQuery({
        ...showAuthorizationOptions(query),
        enabled: !!me.data,
        staleTime: Infinity,
    })
    const answer = useMutation({
        ...approveAppOptions(),
        onSuccess: ({ redirect }) => location.replace(redirect),
    })
    const reply = (rights: string[] | null) =>
        answer.mutate({
            query,
            allow: !!rights,
            rights: (rights ?? []) as ApproveAppInput["rights"],
        })
    if ((me.error as Refused | null)?.status === 401) return signIn
    const problem = me.error ?? asked.error
    if (problem)
        return (
            <AuthPage title="This app can’t be connected" about={problem.message}>
                <a className={bigLink("outline")} href="/">
                    Go to {productName}
                </a>
            </AuthPage>
        )
    if (!asked.data)
        return (
            <AuthPage title="Connect an app">
                <LoadingRows label="Loading the app" rows={3} />
            </AuthPage>
        )
    if (asked.data.redirect)
        return (
            <AuthPage
                title="This app can’t be connected"
                about={`It did not ask in a way that ${productName} supports. The app may know more.`}
            >
                <a className={bigLink()} href={asked.data.redirect}>
                    Back to the app
                </a>
            </AuthPage>
        )
    const app = asked.data
    // Reading is ticked at first. Everything that changes something is for the person to tick.
    const rights =
        ticked ?? app.can.filter((one) => readRights.includes(one) && !app.blocked.includes(one))
    return (
        <AuthPage
            title={"Connect " + app.name + "?"}
            about={"It will act as you, " + me.data!.email + ". Choose what it may do."}
        >
            <RightsPicker
                value={rights}
                can={app.can}
                blocked={app.blocked}
                disabled={answer.isPending}
                onChange={setTicked}
            />
            <p className="text-sm text-muted">
                It never gets more than you have
                {app.agent && ", and works only in projects where AI is allowed"}. You can change
                this or disconnect it in your settings, under Linked apps.
            </p>
            <p className="rounded-[10px] bg-muted px-3 py-2.5 text-[13px] wrap-anywhere">
                {app.from ? (
                    <>
                        The app calls itself “{app.name}”. It comes from <strong>{app.from}</strong>
                        , and nobody here checked it.
                    </>
                ) : app.own ? (
                    "You added this app yourself."
                ) : (
                    `Someone who runs this ${productName} added this app.`
                )}{" "}
                {app.local ? (
                    <>
                        Access goes to a program on this computer. Go on only if you just started it
                        yourself.
                    </>
                ) : app.to ? (
                    <>
                        Access goes to <strong>{app.to}</strong>.
                    </>
                ) : (
                    "Access goes to an app on this device."
                )}
            </p>
            <ErrorText error={answer.error} />
            <div className="flex gap-2">
                <Button
                    variant="outline"
                    size="lg"
                    className="flex-1"
                    disabled={answer.isPending}
                    onClick={() => reply(null)}
                >
                    Cancel
                </Button>
                <Button
                    size="lg"
                    className="flex-1"
                    disabled={answer.isPending || !rights.length}
                    onClick={() => reply(rights)}
                >
                    {answer.isPending && <Spinner className="size-4" />}
                    Allow
                </Button>
            </div>
        </AuthPage>
    )
}
