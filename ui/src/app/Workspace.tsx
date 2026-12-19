import { Button } from "@kam/ui"
import { confirm } from "../shared/lib/confirm"
import { Suspense, useState } from "react"
import { useLocation, useNavigate, useRouter } from "@tanstack/react-router"
import { Inbox, ListChecks } from "@kam/ui/icons"
import { projectArea } from "../features/projects/projectArea"
import { useShownArchived } from "../features/projects/archived"
import { useProjects } from "../features/projects/useProjects"
import { settingsMenu } from "../features/settings/settingsMenu"
import {
    isSettingsSection,
    openSections,
    personalSections,
    type PersonalSection,
    type SettingsSection,
} from "../features/settings/settingsSections"
import { AppLink } from "../shared/components/AppLink"
import { CommandMenu, type ProjectCommand } from "../shared/components/CommandMenu"
import { LoadingRows, LoadingWorkspace } from "../shared/components/Loading"
import { WithSideMenu } from "../shared/components/SideMenu"
import { forgetDrafts } from "../shared/lib/drafts"
import { useBrowserTimeZone, useMe } from "../shared/lib/me"
import { useMutation } from "@tanstack/react-query"
import { logoutOptions } from "../shared/api/hooks/auth"
import { Refused } from "../shared/lib/request"
import { client } from "./client"
import { Login } from "./Login"
import { WorkspaceShell } from "./WorkspaceShell"
import { Gate } from "./Gate"
import {
    InboxFeed,
    PersonalSettings,
    ProjectBoard,
    Search,
    Pilot,
    SettingsPage,
    Directory,
    Wiki,
    MyWork,
    ProjectList,
    BlockedQuestion,
    ArchivedNotice,
    FormerMentions,
    ApiDocs,
} from "./pages"
import { productName } from "../shared/lib/product"

/** The frame with the menu, and the page that the address asks for. */
export function Workspace({
    wiki = false,
    docs = false,
    pilot = false,
    projectKey,
    workspace = "default",
    mine = false,
    inbox = false,
    section,
    provider,
    search = false,
}: {
    wiki?: boolean
    docs?: boolean
    pilot?: boolean
    search?: boolean
    projectKey?: string
    workspace?: string
    mine?: boolean
    inbox?: boolean
    section?: string
    provider?: string
}) {
    const router = useRouter()
    useLocation({ select: (loc) => loc.href })
    const person = useMe()
    useBrowserTimeZone(person.data)
    const projects = useProjects(workspace, !!person.data?.role && !person.data.mustLink)
    const shown = useShownArchived()
    const inMenu =
        projects.data?.filter((project) => !project.archivedAt || shown.isShown(project.id)) ?? []
    const open = projects.data?.find((project) => project.key === projectKey)
    // A project that isn't in the person's list can't be opened: it gets no tabs, whether or not it exists.
    const shownKey = projects.data && !open ? undefined : projectKey
    const navigate = useNavigate()
    const [logoutError, setLogoutError] = useState(false)
    const logoutCall = useMutation(logoutOptions())
    // Signed in through a provider that kam can sign out at as well, the person chooses.
    function logout() {
        const at = person.data?.signOutAt
        if (!at) return signOut(false)
        confirm(
            {
                title: "Sign out of " + at + " too?",
                about: `You signed in with ${at}. ${productName} can sign you out there as well.`,
                action: "Sign out of both",
                other: { action: `${productName} only`, go: () => signOut(false) },
            },
            () => signOut(true),
        )
    }
    async function signOut(atProvider: boolean) {
        setLogoutError(false)
        try {
            const answer = await logoutCall.mutateAsync({ provider: atProvider })
            client.clear()
            forgetDrafts()
            void import("../features/pilot/pilotAnswer").then((m) => m.stopAnswers())
            // Signed out at the provider as well, which sends the browser back to the sign-in page.
            if (answer?.to) location.assign(answer.to)
            else await navigate({ to: "/login", replace: true })
        } catch {
            setLogoutError(true)
        }
    }
    if (person.isError && (person.error as Refused).status === 401) return <Login />
    if (person.isError)
        return (
            <main className="p-8" role="alert">
                {productName} is temporarily unavailable.{" "}
                <Button variant="outline" size="sm" onClick={() => person.refetch()}>
                    Retry
                </Button>
            </main>
        )
    if (!person.data) return <LoadingWorkspace />
    if (!person.data.role || person.data.mustLink)
        return (
            <Gate
                email={person.data.email}
                mustLink={!!person.data.role}
                failed={logoutError}
                retry={() => person.refetch()}
                logout={logout}
            />
        )

    const me = person.data
    const own = section !== undefined && personalSections.find(([id]) => id === section)?.[0]
    // Old integration links are for linking one's own account. Other pages someone may not open say so.
    const settings: SettingsSection | PersonalSection | undefined =
        section === undefined
            ? undefined
            : own ||
              (openSections(me).find(([id]) => id === section)?.[0] ??
                  (section !== "integrations" && isSettingsSection(section) ? section : "accounts"))
    const destinations = [
        { label: "Projects", path: "/projects", current: !mine && !inbox && !settings && !search },
        { label: "My work", path: "/my-work", current: mine },
        { label: "Inbox", path: "/inbox", current: inbox },
        { label: "Wiki", path: "/wiki", current: wiki },
        { label: "Pilot", path: "/pilot", current: pilot },
        { label: "Search", path: "/search", current: search },
        { label: "Settings", path: "/settings/notifications", current: !!settings },
    ]
    const navigation: ProjectCommand[] = [
        ...[...destinations, { label: "Developer docs", path: "/docs" }].map((page) => ({
            id: page.path,
            label: page.label,
            group: "Go to",
            run: () => router.history.push(page.path),
        })),
        ...inMenu.map((project) => ({
            id: "project-" + project.id,
            label: project.key + " " + project.name,
            group: "Projects",
            run: () => router.history.push("/projects/" + encodeURIComponent(project.key)),
        })),
    ]
    const area = projectArea()
    const heading = wiki
        ? "Wiki"
        : docs
          ? "Developer docs"
          : pilot
            ? "Pilot"
            : search
              ? "Search"
              : settings
                ? "Settings"
                : inbox
                  ? "Inbox"
                  : mine
                    ? "My work"
                    : shownKey
                      ? {
                            items: "Work items",
                            settings: "Project settings",
                            cycles: "Cycles",
                            modules: "Modules",
                        }[area]
                      : "Projects"
    return (
        <WorkspaceShell
            person={me.name}
            name={me.instance}
            logout={logout}
            projects={inMenu}
            projectKey={shownKey}
            projectName={open?.name}
            heading={heading}
            commands={
                !shownKey && <CommandMenu title="Workspace commands" commands={() => navigation} />
            }
        >
            <Suspense>
                <FormerMentions />
                <BlockedQuestion />
            </Suspense>
            {logoutError && (
                <p className="px-6 pt-4 text-sm text-red-300" role="alert">
                    Sign-out failed. Try again.
                </p>
            )}
            {open?.archivedAt && (
                <Suspense>
                    <ArchivedNotice key={open.id} workspace={workspace} project={open} />
                </Suspense>
            )}
            {projectKey ? (
                <Suspense fallback={<LoadingRows label="Loading project" className="p-6" />}>
                    <ProjectBoard
                        navigation={navigation}
                        key={projectKey}
                        projectKey={projectKey}
                        workspace={workspace}
                    />
                </Suspense>
            ) : settings ? (
                <div className="min-h-0 flex-1 overflow-auto">
                    <WithSideMenu label="Settings" groups={settingsMenu(me)} current={settings}>
                        <Suspense fallback={<LoadingRows label="Loading settings" />}>
                            {settings === "notifications" ||
                            settings === "security" ||
                            settings === "accounts" ||
                            settings === "linked-apps" ? (
                                <PersonalSettings
                                    key={settings}
                                    section={settings}
                                    workspace={workspace}
                                    me={me}
                                />
                            ) : settings === "integrations" ? (
                                <Directory
                                    key={workspace + provider}
                                    provider={provider}
                                    workspace={workspace}
                                    me={me}
                                />
                            ) : (
                                <SettingsPage key={settings} section={settings} />
                            )}
                        </Suspense>
                    </WithSideMenu>
                </div>
            ) : docs ? (
                <Suspense fallback={<LoadingRows label="Loading developer docs" className="p-6" />}>
                    <ApiDocs />
                </Suspense>
            ) : wiki ? (
                <Suspense fallback={<LoadingRows label="Loading wiki" className="p-6" />}>
                    <Wiki workspace={workspace} />
                </Suspense>
            ) : pilot ? (
                <Suspense fallback={<LoadingRows label="Loading Pilot" className="p-6" />}>
                    <Pilot key={workspace} workspace={workspace} />
                </Suspense>
            ) : (
                <div className="min-h-0 flex-1 overflow-auto">
                    <section className="mx-auto max-w-275 px-[clamp(16px,4vw,52px)] py-8 wrap-anywhere **:[.kam-editor]:text-sm">
                        <h2 className="mb-6 flex items-center gap-3 text-xl font-semibold tracking-tight">
                            {inbox ? <Inbox /> : mine ? <ListChecks /> : null}
                            {heading}
                            {inbox && (
                                <AppLink
                                    className="ml-auto text-sm font-medium text-accent"
                                    href={"/settings/notifications"}
                                >
                                    Notification settings
                                </AppLink>
                            )}
                        </h2>
                        {search ? (
                            <Suspense fallback={<LoadingRows label="Loading search" />}>
                                <Search workspace={workspace} />
                            </Suspense>
                        ) : inbox ? (
                            <Suspense fallback={<LoadingRows label="Loading inbox" />}>
                                <InboxFeed key={workspace} workspace={workspace} />
                            </Suspense>
                        ) : (
                            <Suspense fallback={<LoadingRows label="Loading" />}>
                                {mine ? (
                                    <MyWork workspace={workspace} />
                                ) : (
                                    <ProjectList workspace={workspace} me={me} />
                                )}
                            </Suspense>
                        )}
                    </section>
                </div>
            )}
        </WorkspaceShell>
    )
}
