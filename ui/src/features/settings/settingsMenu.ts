import {
    Activity,
    ArchiveRestore,
    Bell,
    BookOpen,
    CalendarDays,
    ChartColumn,
    CopyPlus,
    History,
    Inbox,
    Keyboard,
    KeyRound,
    LayoutGrid,
    Layers,
    Link2,
    Lock,
    Monitor,
    Pencil,
    Settings2,
    SquareCode,
    Sparkles,
    UserRound,
    UserRoundPlus,
    Webhook,
} from "@kam/ui/icons"
import type { Me } from "../../shared/lib/me"
import type { MenuGroup } from "./components/SectionsFrame"
import {
    openSections,
    personalGroups,
    personalSections,
    settingsGroups,
    type PersonalSection,
    type SettingsSection,
} from "./settingsSections"

const icons: Record<SettingsSection | PersonalSection, typeof Bell> = {
    profile: UserRound,
    dates: CalendarDays,
    appearance: Monitor,
    layout: LayoutGrid,
    writing: Pencil,
    keyboard: Keyboard,
    notifications: Bell,
    memory: Sparkles,
    security: Lock,
    connections: Link2,
    general: Settings2,
    features: Layers,
    defaults: CopyPlus,
    people: UserRound,
    roles: UserRoundPlus,
    "sign-in": KeyRound,
    pilot: Sparkles,
    usage: ChartColumn,
    integrations: Link2,
    delivery: Inbox,
    webhooks: Webhook,
    apps: SquareCode,
    history: History,
    backups: ArchiveRestore,
    background: Activity,
}

const entry = ([id, label]: readonly [
    SettingsSection | PersonalSection,
    string,
    ...unknown[],
]) => ({
    id,
    label,
    Icon: icons[id],
    href: "/settings/" + id,
})

export type SettingsHalf = "you" | "workspace"

/** The groups of one half of Settings: You for everyone, Workspace for the pages the person's roles open. */
export function settingsMenu(me: Me, half: SettingsHalf): MenuGroup[] {
    if (half === "you")
        return personalGroups.map((title) => ({
            title,
            entries: personalSections.filter(([, , group]) => group === title).map(entry),
        }))
    const open = openSections(me)
    // The API reference is its own page, open to everyone signed in, and listed with the connections.
    const docs = { id: "docs", label: "Developer docs", Icon: BookOpen, href: "/docs" }
    return settingsGroups
        .map((title) => ({
            title,
            entries: [
                ...open.filter(([, , , group]) => group === title).map(entry),
                ...(title === "Connections" ? [docs] : []),
            ],
        }))
        .filter((group) => group.entries.length)
}

/** Whether the person sees the Workspace half at all. */
export const seesWorkspace = (me: Me) => openSections(me).length > 0
