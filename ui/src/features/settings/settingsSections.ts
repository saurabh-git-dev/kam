import { can, type Me } from "../../shared/lib/me"

export const personalSections = [
    ["notifications", "Notifications"],
    ["security", "Sign-in and security"],
    ["accounts", "Linked accounts"],
    ["linked-apps", "Linked apps"],
    ["keyboard", "Keyboard"],
    ["memory", "Pilot memory"],
] as const

export const settingsGroups = [
    "People and access",
    "Pilot and AI",
    "Connections",
    "Delivery",
    "Records",
] as const

export const settingsSections = [
    ["general", "General", "brand.manage", "People and access"],
    ["people", "People", "people.manage", "People and access"],
    ["roles", "Roles", "roles.manage", "People and access"],
    ["sign-in", "Sign-in & 2FA", "signin.manage", "People and access"],
    ["pilot", "Pilot settings", "pilot.manage", "Pilot and AI"],
    ["pilot-usage", "Pilot usage", "pilot.manage", "Pilot and AI"],
    ["ai-usage", "AI usage", "ai.manage", "Pilot and AI"],
    ["integrations", "Integrations", "integrations.manage|ai.manage", "Connections"],
    ["webhooks", "Webhooks", "integrations.manage", "Connections"],
    ["apps", "External apps", "integrations.manage", "Connections"],
    ["machines", "Machine accounts", "integrations.manage", "Connections"],
    ["bots", "Bots", "integrations.manage", "Connections"],
    ["channels", "Channels", "integrations.manage", "Delivery"],
    ["email", "Email", "integrations.manage", "Delivery"],
    ["push", "Web push", "integrations.manage", "Delivery"],
    ["history", "History", "history.read", "Records"],
    ["backups", "Backups", "backups.manage", "Records"],
    ["background", "Background work", "jobs.manage", "Records"],
] as const satisfies readonly (readonly [string, string, string, (typeof settingsGroups)[number]])[]

export type SettingsSection = (typeof settingsSections)[number][0]
export type PersonalSection = (typeof personalSections)[number][0]

export const openSections = (me: Me) =>
    settingsSections.filter(([, , needs]) => needs.split("|").some((one) => can(me, one)))

/** Whether this is a page of the workspace settings, open to the person or not. */
export const isSettingsSection = (id: string): id is SettingsSection =>
    settingsSections.some(([one]) => one === id)

/** Whether this is a page of the person's own settings. */
export const isPersonalSection = (id: string): id is PersonalSection =>
    personalSections.some(([one]) => one === id)
