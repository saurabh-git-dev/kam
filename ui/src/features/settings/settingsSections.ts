import { can, type Me } from "../../shared/lib/me"

// The settings of one person. Everyone has them.
export const personalSections = [
    ["notifications", "Notifications"],
    ["security", "Sign-in and security"],
    ["accounts", "Linked accounts"],
    ["linked-apps", "Linked apps"],
] as const

// The groups of the workspace settings, in the order of the menu.
export const settingsGroups = [
    "People and access",
    "Pilot and AI",
    "Connections",
    "Delivery",
    "Records",
] as const

// The settings of the workspace, what someone needs to see each, and their group.
export const settingsSections = [
    ["general", "General", "*", "People and access"],
    ["people", "People", "people.manage", "People and access"],
    ["roles", "Roles", "roles.manage", "People and access"],
    ["sign-in", "Sign-in methods", "*", "People and access"],
    ["pilot", "Pilot AI", "ai.manage", "Pilot and AI"],
    ["integrations", "Integrations", "integrations.manage|ai.manage", "Connections"],
    ["webhooks", "Webhooks", "integrations.manage", "Connections"],
    ["apps", "External apps", "*", "Connections"],
    ["machines", "Machine accounts", "apps.manage", "Connections"],
    ["bots", "Bots", "apps.manage", "Connections"],
    ["email", "Email", "integrations.manage", "Delivery"],
    ["push", "Web push", "integrations.manage", "Delivery"],
    ["history", "History", "history.read", "Records"],
    ["backups", "Backups", "*", "Records"],
    ["background", "Background work", "*", "Records"],
] as const satisfies readonly (readonly [string, string, string, (typeof settingsGroups)[number]])[]

export type SettingsSection = (typeof settingsSections)[number][0]
export type PersonalSection = (typeof personalSections)[number][0]

export const openSections = (me: Me) =>
    settingsSections.filter(([, , needs]) => needs.split("|").some((one) => can(me, one)))

/** Whether this is a page of the workspace settings, open to the person or not. */
export const isSettingsSection = (id: string): id is SettingsSection =>
    settingsSections.some(([one]) => one === id)
