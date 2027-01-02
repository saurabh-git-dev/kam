import {
    Activity,
    ArchiveRestore,
    Bell,
    BookOpen,
    Bot,
    Brain,
    ChartColumn,
    Cpu,
    Gauge,
    History,
    Inbox,
    Keyboard,
    KeyRound,
    Link2,
    Lock,
    Mail,
    Settings2,
    Sparkles,
    UserRound,
    UserRoundPlus,
    Webhook,
} from "@kam/ui/icons"
import { can, type Me } from "../../shared/lib/me"
import type { MenuGroup } from "./components/SectionsFrame"
import {
    openSections,
    personalSections,
    settingsGroups,
    type PersonalSection,
    type SettingsSection,
} from "./settingsSections"

const icons: Record<SettingsSection | PersonalSection, typeof Bell> = {
    notifications: Bell,
    security: Lock,
    accounts: Link2,
    "linked-apps": KeyRound,
    keyboard: Keyboard,
    memory: Brain,
    general: Settings2,
    people: UserRound,
    roles: UserRoundPlus,
    "sign-in": KeyRound,
    pilot: Sparkles,
    "pilot-usage": ChartColumn,
    "ai-usage": Gauge,
    integrations: Link2,
    webhooks: Webhook,
    apps: KeyRound,
    machines: Cpu,
    bots: Bot,
    channels: Inbox,
    email: Mail,
    push: Bell,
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

export function settingsMenu(me: Me): MenuGroup[] {
    const open = openSections(me)
    // The API reference is its own page, open to everyone signed in, and listed with the connections.
    const docs = { id: "docs", label: "Developer docs", Icon: BookOpen, href: "/docs" }
    return [
        {
            title: "Personal",
            entries: personalSections
                .filter(([id]) => id !== "memory" || can(me, "memories.read"))
                .map(entry),
        },
        ...settingsGroups.map((title) => ({
            title,
            entries: [
                ...open.filter(([, , , group]) => group === title).map(entry),
                ...(title === "Connections" ? [docs] : []),
            ],
        })),
    ].filter((group) => group.entries.length)
}
