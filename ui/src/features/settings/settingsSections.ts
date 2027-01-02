import { can, type Me } from "../../shared/lib/me"

export const personalGroups = ["Yourself", "Staying in touch", "Access"] as const

/** The pages under You: how kam looks and behaves for the person, saved on their account. */
export const personalSections = [
    ["profile", "Profile", "Yourself"],
    ["dates", "Dates", "Yourself"],
    ["appearance", "Appearance", "Yourself"],
    ["layout", "Layout", "Yourself"],
    ["writing", "Writing", "Yourself"],
    ["keyboard", "Keyboard", "Yourself"],
    ["notifications", "Notifications", "Staying in touch"],
    ["memory", "Pilot", "Staying in touch"],
    ["security", "Sign-in and security", "Access"],
    ["connections", "Connections", "Access"],
] as const satisfies readonly (readonly [string, string, (typeof personalGroups)[number]])[]

export const settingsGroups = [
    "Workspace",
    "People and access",
    "Pilot and AI",
    "Connections",
    "Records",
] as const

/** The pages under Workspace, each behind a permission; "a|b" opens to either. */
export const settingsSections = [
    ["general", "General", "brand.manage", "Workspace"],
    ["features", "Features", "features.manage", "Workspace"],
    ["defaults", "Defaults", "features.manage", "Workspace"],
    ["people", "People", "people.manage", "People and access"],
    ["roles", "Roles", "roles.manage", "People and access"],
    ["sign-in", "Sign-in and 2FA", "signin.manage", "People and access"],
    ["pilot", "Pilot", "pilot.manage", "Pilot and AI"],
    ["usage", "Usage", "pilot.manage|ai.manage", "Pilot and AI"],
    ["integrations", "Integrations", "integrations.manage|ai.manage", "Connections"],
    ["delivery", "Delivery", "integrations.manage", "Connections"],
    ["webhooks", "Webhooks", "integrations.manage", "Connections"],
    ["apps", "Apps and API", "integrations.manage", "Connections"],
    ["history", "History", "history.read", "Records"],
    ["backups", "Backups", "backups.manage", "Records"],
    ["background", "Background work", "jobs.manage", "Records"],
] as const satisfies readonly (readonly [string, string, string, (typeof settingsGroups)[number]])[]

/** Pages that became a tab of another one, with the page and the tab; old links go there. */
export const movedSections: Record<string, [string, string]> = {
    accounts: ["connections", "accounts"],
    "linked-apps": ["connections", "apps"],
    "pilot-usage": ["usage", "pilot"],
    "ai-usage": ["usage", "ai"],
    channels: ["delivery", "channels"],
    email: ["delivery", "email"],
    push: ["delivery", "push"],
    machines: ["apps", "machines"],
    bots: ["apps", "bots"],
}

export type SettingsSection = (typeof settingsSections)[number][0]
export type PersonalSection = (typeof personalSections)[number][0]

export const opens = (me: Me | undefined, needs: string) =>
    needs.split("|").some((one) => can(me, one))

export const openSections = (me: Me) => settingsSections.filter(([, , needs]) => opens(me, needs))

/** Whether this is a page of the workspace settings, open to the person or not. */
export const isSettingsSection = (id: string): id is SettingsSection =>
    settingsSections.some(([one]) => one === id)

/** Whether this is a page of the person's own settings. */
export const isPersonalSection = (id: string): id is PersonalSection =>
    personalSections.some(([one]) => one === id)
