// kam's own settings: people, roles, machine accounts, sign-in providers, backups and the rest, on the generated
// client. Every list here keeps the key ["settings", path] that a change invalidates.
import {
    SettingsApi,
    type BackUpNowInput,
    type ClearIntegrationErrorInput,
    type ClearWorkErrorInput,
    type DeactivatePersonInput,
    type MachineInput,
    type NewMachineKeyInput,
    type AddPersonInput,
    type PersonInput,
    type RemoveRoleInput,
    type RenameKamInput,
    type RestoreInput,
    type ResumeSignInInput,
    type SaveMachineInput,
    type SaveProviderInput,
    type SaveRoleInput,
    type SaveExternalAppsInput,
    type SaveRulesInput,
    type SettingsInput,
    type TestBackupStorageInput,
} from "@kam/api"
import { mutationOptions, queryOptions } from "@tanstack/react-query"
import { configuration } from "../client"

export const settingsApi = /* @__PURE__ */ new SettingsApi(configuration)

export const settingsKeys = {
    all: ["settings"] as const,
    of: (path: string) => [...settingsKeys.all, path] as const,
    restoreStatus: (since: number) => ["restore-status", since] as const,
}

export const listRolesOptions = () =>
    queryOptions({
        queryKey: settingsKeys.of("/roles"),
        queryFn: async ({ signal }) => (await settingsApi.listRoles({ signal })).items,
    })

export const listPeopleOptions = () =>
    queryOptions({
        queryKey: settingsKeys.of("/people"),
        queryFn: async ({ signal }) => (await settingsApi.listPeople({ signal })).items,
    })

export const listMachinesOptions = () =>
    queryOptions({
        queryKey: settingsKeys.of("/machines"),
        queryFn: async ({ signal }) => (await settingsApi.listMachines({ signal })).items,
    })

export const listProvidersOptions = () =>
    queryOptions({
        queryKey: settingsKeys.of("/providers"),
        queryFn: ({ signal }) => settingsApi.listProviders({ signal }),
    })

export const showOnboardingOptions = () =>
    queryOptions({
        queryKey: settingsKeys.of("/onboarding"),
        queryFn: ({ signal }) => settingsApi.showOnboarding({ signal }),
    })

export const showHistoryOptions = () =>
    queryOptions({
        queryKey: settingsKeys.of("/history"),
        queryFn: async ({ signal }) => (await settingsApi.showHistory({ signal })).items,
    })

export const showRulesOptions = () =>
    queryOptions({
        queryKey: settingsKeys.of("/rules"),
        queryFn: ({ signal }) => settingsApi.showRules({ signal }),
    })

export const showExternalAppsOptions = () =>
    queryOptions({
        queryKey: settingsKeys.of("/external-apps"),
        queryFn: ({ signal }) => settingsApi.showExternalApps({ signal }),
    })

export const backgroundWorkOptions = () =>
    queryOptions({
        queryKey: settingsKeys.of("/background-work"),
        queryFn: async ({ signal }) => (await settingsApi.backgroundWork({ signal })).items,
    })

export const pausedSignInOptions = () =>
    queryOptions({
        queryKey: settingsKeys.of("/sign-in-paused"),
        queryFn: async ({ signal }) => (await settingsApi.pausedSignIn({ signal })).items,
    })

export const integrationErrorsOptions = () =>
    queryOptions({
        queryKey: settingsKeys.of("/integration-errors"),
        queryFn: async ({ signal }) => (await settingsApi.integrationErrors({ signal })).items,
    })

export const showBackupsOptions = () =>
    queryOptions({
        queryKey: settingsKeys.of("/backups"),
        queryFn: ({ signal }) => settingsApi.showBackups({ signal }),
    })

export const listBackupsOptions = () =>
    queryOptions({
        queryKey: settingsKeys.of("/backups/list"),
        queryFn: async ({ signal }) => (await settingsApi.listBackups({ signal })).items,
    })

export const restoreStatusOptions = (since: number) =>
    queryOptions({
        queryKey: settingsKeys.restoreStatus(since),
        queryFn: ({ signal }) => settingsApi.restoreStatus({ signal }),
    })

export const saveRoleOptions = () =>
    mutationOptions({ mutationFn: (body: SaveRoleInput) => settingsApi.saveRole({ body }) })

export const removeRoleOptions = () =>
    mutationOptions({ mutationFn: (body: RemoveRoleInput) => settingsApi.removeRole({ body }) })

export const saveRulesOptions = () =>
    mutationOptions({ mutationFn: (body: SaveRulesInput) => settingsApi.saveRules({ body }) })

export const saveExternalAppsOptions = () =>
    mutationOptions({
        mutationFn: (body: SaveExternalAppsInput) => settingsApi.saveExternalApps({ body }),
    })

export const addPersonOptions = () =>
    mutationOptions({ mutationFn: (body: AddPersonInput) => settingsApi.addPerson({ body }) })

export const changePersonOptions = () =>
    mutationOptions({
        mutationFn: ({ person, body }: { person: string; body: PersonInput }) =>
            settingsApi.changePerson({ person, body }),
    })

export const setPersonRoleOptions = () =>
    mutationOptions({
        mutationFn: ({ person, role }: { person: string; role: string }) =>
            settingsApi.setPersonRole({ person, body: { role } }),
    })

export const allowPasswordOptions = () =>
    mutationOptions({
        mutationFn: ({ person, allowed }: { person: string; allowed: boolean }) =>
            settingsApi.allowPassword({ person, body: { allowed } }),
    })

export const unlinkPersonProviderOptions = () =>
    mutationOptions({
        mutationFn: ({ person, provider }: { person: string; provider: string }) =>
            settingsApi.unlinkPersonProvider({ person, provider }),
    })

export const resetTwoStepOptions = () =>
    mutationOptions({ mutationFn: (person: string) => settingsApi.resetTwoStep({ person }) })

export const signOutPersonOptions = () =>
    mutationOptions({ mutationFn: (person: string) => settingsApi.signOutPerson({ person }) })

export const personSessionsOptions = (person: string) =>
    queryOptions({
        queryKey: settingsKeys.of("/people/" + person + "/sessions"),
        queryFn: async ({ signal }) =>
            (await settingsApi.personSessions({ person }, { signal })).items,
    })

export const endPersonSessionOptions = () =>
    mutationOptions({
        mutationFn: ({ person, session }: { person: string; session: string }) =>
            settingsApi.endPersonSession({ person, session }),
    })

export const personPasswordLinkOptions = () =>
    mutationOptions({ mutationFn: (person: string) => settingsApi.personPasswordLink({ person }) })

export const emailPasswordLinkOptions = () =>
    mutationOptions({ mutationFn: (person: string) => settingsApi.emailPasswordLink({ person }) })

export const deactivatePersonOptions = () =>
    mutationOptions({
        mutationFn: ({ person, body }: { person: string; body: DeactivatePersonInput }) =>
            settingsApi.deactivatePerson({ person, body }),
    })

export const activatePersonOptions = () =>
    mutationOptions({ mutationFn: (person: string) => settingsApi.activatePerson({ person }) })

export const deletePersonOptions = () =>
    mutationOptions({ mutationFn: (person: string) => settingsApi.deletePerson({ person }) })

export const anonymizePersonOptions = () =>
    mutationOptions({ mutationFn: (person: string) => settingsApi.anonymizePerson({ person }) })

export const saveMachineOptions = () =>
    mutationOptions({ mutationFn: (body: SaveMachineInput) => settingsApi.saveMachine({ body }) })

export const newMachineKeyOptions = () =>
    mutationOptions({
        mutationFn: (body: NewMachineKeyInput) => settingsApi.newMachineKey({ body }),
    })

export const removeMachineKeyOptions = () =>
    mutationOptions({
        mutationFn: (body: MachineInput) => settingsApi.removeMachineKey({ body }),
    })

export const removeMachineOptions = () =>
    mutationOptions({
        mutationFn: (body: MachineInput) => settingsApi.removeMachine({ body }),
    })

export const addProviderOptions = () =>
    mutationOptions({ mutationFn: (body: SaveProviderInput) => settingsApi.addProvider({ body }) })

export const updateProviderOptions = () =>
    mutationOptions({
        mutationFn: ({ provider, body }: { provider: string; body: SaveProviderInput }) =>
            settingsApi.updateProvider({ provider, body }),
    })

export const removeProviderOptions = () =>
    mutationOptions({ mutationFn: (provider: string) => settingsApi.removeProvider({ provider }) })

export const testProviderOptions = () =>
    mutationOptions({ mutationFn: (provider: string) => settingsApi.testProvider({ provider }) })

export const renameKamOptions = () =>
    mutationOptions({ mutationFn: (body: RenameKamInput) => settingsApi.renameKam({ body }) })

export const uploadLogoOptions = () =>
    mutationOptions({ mutationFn: (file: File) => settingsApi.uploadLogo({ body: file }) })

export const removeLogoOptions = () =>
    mutationOptions({ mutationFn: () => settingsApi.removeLogo() })

export const setOnboardingOptions = () =>
    mutationOptions({ mutationFn: (step: string) => settingsApi.setOnboarding({ body: { step } }) })

export const clearWorkErrorOptions = () =>
    mutationOptions({
        mutationFn: (body: ClearWorkErrorInput) => settingsApi.clearWorkError({ body }),
    })

export const resumeSignInOptions = () =>
    mutationOptions({ mutationFn: (body: ResumeSignInInput) => settingsApi.resumeSignIn({ body }) })

export const clearIntegrationErrorOptions = () =>
    mutationOptions({
        mutationFn: (body: ClearIntegrationErrorInput) =>
            settingsApi.clearIntegrationError({ body }),
    })

export const saveBackupsOptions = () =>
    mutationOptions({ mutationFn: (body: SettingsInput) => settingsApi.saveBackups({ body }) })

export const backUpNowOptions = () =>
    mutationOptions({ mutationFn: (body: BackUpNowInput) => settingsApi.backUpNow({ body }) })

export const testBackupStorageOptions = () =>
    mutationOptions({
        mutationFn: (body: TestBackupStorageInput) => settingsApi.testBackupStorage({ body }),
    })

export const checkRestoreOptions = () =>
    mutationOptions({ mutationFn: (body: RestoreInput) => settingsApi.checkRestore({ body }) })

export const restoreOptions = () =>
    mutationOptions({ mutationFn: (body: RestoreInput) => settingsApi.restore({ body }) })

export const adminNoticesOptions = () =>
    queryOptions({
        queryKey: ["root-notices"],
        queryFn: async ({ signal }) => (await settingsApi.adminNotices({ signal })).items,
    })

export const dismissAdminNoticeOptions = () =>
    mutationOptions({
        mutationFn: (id: number) => settingsApi.dismissAdminNotice({ body: { id } }),
    })

/** Accounts of programs, and accounts that were deleted or deactivated. A change to people invalidates the key. */
export const markedAccountsOptions = () =>
    queryOptions({
        queryKey: ["marked-accounts"],
        queryFn: async ({ signal }) => (await settingsApi.markedAccounts({ signal })).items,
    })

export const releasesOptions = () =>
    queryOptions({
        queryKey: settingsKeys.of("/releases"),
        queryFn: ({ signal }) => settingsApi.showReleases({}, { signal }),
    })
export const refetchReleasesOptions = () =>
    mutationOptions({ mutationFn: () => settingsApi.showReleases({ refetch: true }) })
