import { Button } from "@kam/ui"
import { Suspense } from "react"
import { useLocation, useRouter } from "@tanstack/react-router"
import { BellRing, FolderKanban, Inbox, ListChecks, Search as SearchIcon } from "@kam/ui/icons"
import { LoadingProject } from "../features/projects/LoadingProject"
import { projectArea } from "../features/projects/projectArea"
import { useShownArchived } from "../features/projects/archived"
import { useProjects } from "../features/projects/useProjects"
import {
    isPersonalSection,
    isSettingsSection,
    openSections,
    personalSections,
    type PersonalSection,
    type SettingsSection,
} from "../features/settings/settingsSections"
import { AppLink } from "../shared/components/AppLink"
import { CommandMenu, type ProjectCommand } from "../shared/components/CommandMenu"
import { LoadingApp, LoadingRows } from "../shared/components/Loading"
import * as Loading from "../shared/components/LoadingPages"
import { can, useBrowserTimeZone, useMe } from "../shared/lib/me"
import { Refused } from "../shared/lib/request"
import { useSignOut } from "./useSignOut"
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
    Integrations,
    Wiki,
    Discussions,
    MyWork,
    ProjectList,
    BlockedQuestion,
    ArchivedNotice,
    FormerMentions,
    ApiDocs,
    Reminders,
    SettingsFrame,
} from "./pages"
import { productName } from "../shared/lib/product"

// The icon before the title of a page laid out here; the list of projects has the folder.
const pageIcons = { Inbox, Reminders: BellRing, "My work": ListChecks, Search: SearchIcon }

export function Workspace({
    wiki = false,
    discussions = false,
    docs = false,
    pilot = false,
    projectKey,
    workspace = "default",
    mine = false,
    inbox = false,
    reminders = false,
    section,
    provider,
    search = false,
}: {
    wiki?: boolean
    discussions?: boolean
    docs?: boolean
    pilot?: boolean
    search?: boolean
    projectKey?: string
    workspace?: string
    mine?: boolean
    inbox?: boolean
    reminders?: boolean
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
    const { logout, failed: logoutError } = useSignOut(person.data?.signOutAt)
    if (person.isError && (person.error as Refused).status === 401) return <Login />
    // A failed refresh keeps the person's local copy on screen.
    if (person.isError && !person.data)
        return (
            <main className="p-8" role="alert">
                {productName} is temporarily unavailable.{" "}
                <Button variant="outline" size="sm" onClick={() => person.refetch()}>
                    Retry
                </Button>
            </main>
        )
    // Not the frame of the page: without a session the sign-in comes, and the frame would flash before it.
    if (!person.data) return <LoadingApp />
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
                  (section !== "integrations" && isSettingsSection(section)
                      ? section
                      : "connections"))
    const destinations = [
        { label: "Projects", path: "/projects", current: !mine && !inbox && !settings && !search },
        { label: "My work", path: "/my-work", current: mine },
        { label: "Inbox", path: "/inbox", current: inbox },
        { label: "Wiki", path: "/wiki", current: wiki },
        { label: "Discussions", path: "/discussions", current: discussions },
        { label: "Pilot chat", path: "/pilot", current: pilot },
        ...(can(me, "reminders.read")
            ? [{ label: "Reminders", path: "/reminders", current: reminders }]
            : []),
        { label: "Search", path: "/search", current: search },
        { label: "Settings", path: "/settings/profile", current: !!settings },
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
        : discussions
          ? "Discussions"
          : docs
            ? "Developer docs"
            : pilot
              ? "Pilot chat"
              : search
                ? "Search"
                : settings
                  ? "Settings"
                  : inbox || reminders
                    ? inbox
                        ? "Inbox"
                        : "Reminders"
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
    const HeadingIcon = pageIcons[heading as keyof typeof pageIcons] ?? FolderKanban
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
                <p className="px-6 pt-4 text-sm text-bad" role="alert">
                    Sign-out failed. Try again.
                </p>
            )}
            {open?.archivedAt && (
                <Suspense>
                    <ArchivedNotice key={open.id} workspace={workspace} project={open} />
                </Suspense>
            )}
            {projectKey ? (
                <Suspense fallback={<LoadingProject area={area} />}>
                    <ProjectBoard
                        navigation={navigation}
                        key={projectKey}
                        projectKey={projectKey}
                        workspace={workspace}
                    />
                </Suspense>
            ) : settings ? (
                <Suspense fallback={<Loading.LoadingSettings />}>
                    <SettingsFrame me={me} current={settings}>
                        <Suspense fallback={<LoadingRows label="Loading settings" />}>
                            {isPersonalSection(settings) ? (
                                <PersonalSettings
                                    key={settings}
                                    section={settings}
                                    workspace={workspace}
                                    me={me}
                                />
                            ) : settings === "integrations" ? (
                                <Integrations
                                    key={workspace + provider}
                                    provider={provider}
                                    workspace={workspace}
                                    me={me}
                                />
                            ) : (
                                <SettingsPage key={settings} section={settings} />
                            )}
                        </Suspense>
                    </SettingsFrame>
                </Suspense>
            ) : docs ? (
                <Suspense fallback={<LoadingRows label="Loading developer docs" className="p-6" />}>
                    <ApiDocs />
                </Suspense>
            ) : wiki ? (
                <Suspense fallback={<Loading.LoadingWiki />}>
                    <Wiki workspace={workspace} />
                </Suspense>
            ) : discussions ? (
                <Suspense fallback={<Loading.LoadingWiki />}>
                    <Discussions />
                </Suspense>
            ) : pilot ? (
                <Suspense fallback={<Loading.LoadingPilot />}>
                    <Pilot key={workspace} workspace={workspace} />
                </Suspense>
            ) : (
                <div className="slim-scrollbar min-h-0 flex-1 overflow-auto">
                    <section className="mx-auto max-w-275 px-[clamp(16px,4vw,52px)] py-8 wrap-anywhere **:[.kam-editor]:text-sm">
                        <h2 className="mb-6 flex items-center gap-3 text-xl font-semibold tracking-tight">
                            <HeadingIcon />
                            {heading}
                            {inbox && (
                                <AppLink
                                    className="ml-auto text-sm font-medium text-primary-text"
                                    href={"/settings/notifications"}
                                >
                                    Notification settings
                                </AppLink>
                            )}
                        </h2>
                        {search ? (
                            <Suspense fallback={<Loading.LoadingResults />}>
                                <Search workspace={workspace} />
                            </Suspense>
                        ) : inbox || reminders ? (
                            <Suspense fallback={<Loading.List page={{ inbox, reminders }} />}>
                                {inbox ? (
                                    <InboxFeed key={workspace} workspace={workspace} />
                                ) : (
                                    <Reminders workspace={workspace} />
                                )}
                            </Suspense>
                        ) : (
                            <Suspense fallback={<Loading.List page={{ mine }} />}>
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
