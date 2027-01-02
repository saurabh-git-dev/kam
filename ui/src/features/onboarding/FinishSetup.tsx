import { useQuery } from "@tanstack/react-query"
import { useRef } from "react"
import { Button, cn } from "@kam/ui"
import {
    ChevronRight,
    FolderKanban,
    GitBranch,
    Mail,
    MessageSquare,
    Settings2,
    Sparkles,
    UserRoundPlus,
    X,
} from "@kam/ui/icons"
import { authKeys } from "../../shared/api/hooks/auth"
import { setOnboardingOptions, showOnboardingOptions } from "../../shared/api/hooks/settings"
import { useAction } from "../../shared/api/useAction"
import { AppLink } from "../../shared/components/AppLink"
import { ErrorText } from "../../shared/components/ErrorText"
import type { Me } from "../../shared/lib/me"
import { SetupGuide } from "./components/SetupGuide"

const connections = "/settings/integrations"

const parts = [
    { id: "team", name: "Name your team", href: "/settings/general", Icon: Settings2 },
    { id: "email", name: "Set up email", href: "/settings/delivery?tab=email", Icon: Mail },
    { id: "project", name: "Create a project", href: "", Icon: FolderKanban },
    { id: "people", name: "Invite people", href: "/settings/people", Icon: UserRoundPlus },
    { id: "chat", name: "Connect Slack", href: connections, Icon: MessageSquare },
    { id: "codehost", name: "Connect a code host", href: connections, Icon: GitBranch },
    { id: "pilot", name: "Set up Pilot", href: "/settings/pilot", Icon: Sparkles },
]

const row = cn("flex w-full items-center gap-2.5 rounded-md px-2 py-1.5 text-left hover:bg-hover")

/** What is left to set up on a new kam. The server tells only Root, and only until it is over. */
export function FinishSetup({ me, onNewProject }: { me: Me; onNewProject: () => void }) {
    const going = !!me.onboarding && me.onboarding !== "done"
    const setup = useQuery({ ...showOnboardingOptions(), enabled: going })
    const dismiss = useAction(setOnboardingOptions(), [
        authKeys.me(),
        showOnboardingOptions().queryKey,
    ])
    const left = parts.filter((part) => setup.data?.left.includes(part.id))
    const card = useRef<HTMLElement>(null)
    if (!going || !left.length) return null
    return (
        <section
            ref={card}
            aria-labelledby="finish-setup"
            className="relative mb-5 overflow-hidden rounded-xl border border-line bg-panel p-3"
        >
            <header className="flex items-center gap-2.5 pl-2">
                <SetupGuide left={left.length} card={card} />
                <h3 id="finish-setup" className="flex-1 font-semibold">
                    Finish setting up
                </h3>
                <Button
                    variant="ghost"
                    size="icon-sm"
                    aria-label="Dismiss"
                    title="Dismiss"
                    disabled={dismiss.isPending}
                    onClick={() => dismiss.mutate("done")}
                >
                    <X size={15} />
                </Button>
            </header>
            <ul className="mt-1 grid gap-x-3 sm:grid-cols-2">
                {left.map(({ id, name, href, Icon }) => {
                    const text = (
                        <>
                            <Icon size={16} className="text-primary-text" />
                            <span className="min-w-0 flex-1">{name}</span>
                            <ChevronRight size={14} className="text-ink-faint" />
                        </>
                    )
                    return (
                        <li key={id}>
                            {href ? (
                                <AppLink className={row} href={href}>
                                    {text}
                                </AppLink>
                            ) : (
                                <button type="button" className={row} onClick={onNewProject}>
                                    {text}
                                </button>
                            )}
                        </li>
                    )
                })}
            </ul>
            <ErrorText error={dismiss.error} />
        </section>
    )
}
