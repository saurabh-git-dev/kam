import { Suspense, useState, type ReactNode } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { Navigate } from "@tanstack/react-router"
import { Button, Skeleton } from "@kam/ui"
import { authKeys, setupRootOptions, showSetupOptions } from "../../shared/api/hooks/auth"
import {
    atSetupStep,
    useBrowserTimeZone,
    useMe,
    type Me,
    type SetupStep,
} from "../../shared/lib/me"
import { productName } from "../../shared/lib/product"
import { AuthPage, PageStep } from "../sign-in/AuthPage"
import { SecondStep } from "../sign-in/lazySteps"
import { Account } from "./components/Account"
import { EmailCheck } from "./components/EmailCheck"
import { FirstProject } from "./components/FirstProject"
import { Invite } from "./components/Invite"
import { Locked } from "./components/Locked"
import { SetupRestore } from "./components/SetupRestore"
import { Team } from "./components/Team"
import { Welcome } from "./components/Welcome"
import { useSetupStep } from "./hooks/useSetupStep"

const numbers = { welcome: 1, account: 2, team: 3, email: 4, project: 5, people: 6 }

type Page = "welcome" | "account" | "restore"

/** Sets up a kam without a Root: the first account, and on a new kam the team after it. The server says what is open. */
export function SetUp() {
    const client = useQueryClient()
    const setup = useQuery({
        ...showSetupOptions(),
        refetchInterval: (query) => (query.state.data?.access === "closed" ? false : 30_000),
    })
    const [page, setPage] = useState<Page>("welcome")
    // A kam that is in use has no team to set up, so there it ends with the account.
    const [counted, setCounted] = useState(true)
    async function signedIn() {
        // The session first: once setup is closed, this page goes on with it.
        await client.resetQueries({ queryKey: authKeys.me() })
        await client.refetchQueries({ queryKey: authKeys.showSetup() })
    }
    const start = useMutation({
        ...setupRootOptions(),
        onSuccess: (next) => (next ? undefined : signedIn()),
        onError: () => client.invalidateQueries({ queryKey: authKeys.showSetup() }),
    })
    const numbered = (step: keyof typeof numbers, children: ReactNode) =>
        counted ? (
            <PageStep value={{ step: numbers[step], of: numbers.people }}>{children}</PageStep>
        ) : (
            children
        )

    // Only where the settings ask for a second step, which a new kam does not.
    if (start.data)
        return (
            <Suspense fallback={null}>
                <SecondStep
                    next={start.data}
                    onBack={() => location.assign("/login")}
                    onDone={async () => {
                        await signedIn()
                        start.reset()
                    }}
                />
            </Suspense>
        )
    // A restore brings accounts, so setup closes under it. It shows its own end.
    if (page === "restore")
        return numbered(
            "welcome",
            <AuthPage
                title="Restore from a backup"
                about={`${productName} reads the database backups in your S3 storage. Files aren't copied back: ${productName} uses the storage in its KAM_S3_ settings.`}
            >
                <SetupRestore
                    needsCode={setup.data?.access === "code"}
                    onEmpty={() => setPage("welcome")}
                />
            </AuthPage>,
        )
    if (!setup.data)
        return (
            <AuthPage title={`Set up this ${productName}`}>
                {setup.error ? (
                    <>
                        <p role="alert">{setup.error.message}</p>
                        <Button size="lg" onClick={() => setup.refetch()}>
                            Try again
                        </Button>
                    </>
                ) : (
                    <Skeleton className="h-28" />
                )}
            </AuthPage>
        )
    const { access, fresh } = setup.data
    if (access === "closed") return <TeamSteps />
    if (access === "locked") return <Locked fresh={fresh} onCheck={() => setup.refetch()} />
    const open = (next: Page) => {
        setCounted(fresh)
        setPage(next)
    }
    if (page === "account")
        return numbered(
            "account",
            <Account
                needsCode={access === "code"}
                busy={start.isPending}
                error={start.error?.message}
                onBack={() => setPage("welcome")}
                onSubmit={(account) => start.mutate(account)}
            />,
        )
    const welcome = (
        <Welcome
            setup={setup.data}
            onStart={() => open("account")}
            onRestore={() => open("restore")}
        />
    )
    return fresh ? numbered("welcome", welcome) : welcome
}

function TeamSteps() {
    const me = useMe()
    useBrowserTimeZone(me.data)
    if (me.isPending)
        return (
            <AuthPage title={`Set up this ${productName}`}>
                <Skeleton className="h-28" />
            </AuthPage>
        )
    const step = atSetupStep(me.data)
    // The start page asks to sign in, or shows what is there.
    if (!me.data || !step) return <Navigate to="/" replace />
    return (
        <PageStep value={{ step: numbers[step], of: numbers.people }}>
            <Step key={step} me={me.data} step={step} />
        </PageStep>
    )
}

function Step({ me, step }: { me: Me; step: SetupStep }) {
    const steps = useSetupStep(step)
    if (step === "team") return <Team me={me} steps={steps} />
    if (step === "email") return <EmailCheck me={me} steps={steps} />
    if (step === "project") return <FirstProject steps={steps} />
    return <Invite steps={steps} />
}
