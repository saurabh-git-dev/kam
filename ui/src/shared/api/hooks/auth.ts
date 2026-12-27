import type { AuthApi } from "@kam/api/auth"
import {
    type AddPasskeyInput,
    type ApproveAppInput,
    type ChangeConnectedAppInput,
    type CodeInput,
    type ForgotPasswordInput,
    type LoginInput,
    type LogoutInput,
    type NewOwnSecretInput,
    type RemoveOwnAppInput,
    type RemoveStepInput,
    type SaveOwnAppInput,
    type SetupRestoreInput,
    type SetupRootInput,
    type TwoStepPreferInput,
    type TwoStepProveInput,
    type UsePasskeyInput,
    type UsePasswordLinkInput,
} from "@kam/api"
import { mutationOptions, queryOptions } from "@tanstack/react-query"
import { brief, configuration } from "../client"
import { whenSignedIn } from "../../lib/signedIn"

// The sign-in client is large and the first screen needs only who is signed in, so its code loads with the first call.
let loading: Promise<AuthApi> | undefined
const loaded = () =>
    (loading ??= import("@kam/api/auth").then(({ AuthApi }) => new AuthApi(configuration)))

type Call = (...args: never[]) => Promise<unknown>

/** Puts the call name on own the first time it is asked for, so it exists like a method of the client. */
function wrap(own: Record<string, Call>, name: string | symbol) {
    // "then" stays absent, or awaiting this object would call the API.
    if (typeof name !== "string" || name === "then" || name in own) return
    own[name] = (...args) =>
        loaded().then((api) => (api[name as keyof AuthApi] as Call).apply(api, args))
}

/** The sign-in API. Each call waits for the client's code the first time; tests may replace a call with a spy. */
export const authApi = new Proxy({} as Record<string, Call>, {
    get: (own, name) => (wrap(own, name), own[name as string]),
    has: (own, name) => (wrap(own, name), name in own),
    getOwnPropertyDescriptor: (own, name) => (
        wrap(own, name),
        Reflect.getOwnPropertyDescriptor(own, name)
    ),
}) as unknown as AuthApi

export const authKeys = {
    me: () => ["me"] as const,
    showAuthorization: (query: string) => ["authorize", query] as const,
    calendarLink: () => ["calendar-link"] as const,
    connectedApps: () => ["connected-apps"] as const,
    sessions: () => ["sessions"] as const,
    ownApps: () => ["own-apps"] as const,
    myProviders: () => ["sign-in-providers"] as const,
    timeZones: () => ["time-zones"] as const,
    twoStep: () => ["two-step"] as const,
    /** The secret of a new authenticator app, while signing in or in the personal settings. */
    setup: (place: SecondSteps["place"]) => ["two-step-setup", place] as const,
    showSetup: () => ["setup"] as const,
    signInOptions: () => ["auth-options"] as const,
    pendingLink: () => ["pending-link"] as const,
    showPasswordLink: (token: string) => ["password-link", token] as const,
}

/** The signed-in person. It waits 15 seconds for kam: the whole app waits for it. */
export const showMeOptions = () =>
    queryOptions({
        queryKey: authKeys.me(),
        queryFn: ({ signal }) => whenSignedIn(() => authApi.showMe(brief(signal))),
    })

export const setTimeZoneOptions = () =>
    mutationOptions({
        mutationFn: (timeZone: string) => authApi.setTimeZone({ body: { timeZone } }),
    })

export const timeZonesOptions = () =>
    queryOptions({
        queryKey: authKeys.timeZones(),
        queryFn: async ({ signal }) => (await authApi.timeZones({ signal })).items,
    })

export const showAuthorizationOptions = (query: string) =>
    queryOptions({
        queryKey: authKeys.showAuthorization(query),
        // withPreMiddleware returns a client at once, so it needs the loaded client, not authApi.
        queryFn: async ({ signal }) =>
            (await loaded())
                .withPreMiddleware(async ({ url, init }) => ({ url: url + "?" + query, init }))
                .showAuthorization({ signal }),
    })

export const approveAppOptions = () =>
    mutationOptions({ mutationFn: (body: ApproveAppInput) => authApi.approveApp({ body }) })

export const calendarLinkOptions = () =>
    queryOptions({
        queryKey: authKeys.calendarLink(),
        queryFn: ({ signal }) => authApi.calendarLink({ signal }),
    })

export const newCalendarLinkOptions = () =>
    mutationOptions({ mutationFn: () => authApi.newCalendarLink() })

export const removeCalendarLinkOptions = () =>
    mutationOptions({ mutationFn: () => authApi.removeCalendarLink() })

export const connectedAppsOptions = () =>
    queryOptions({
        queryKey: authKeys.connectedApps(),
        queryFn: async ({ signal }) => (await authApi.connectedApps({ signal })).items,
    })

export const changeConnectedAppOptions = () =>
    mutationOptions({
        mutationFn: ({ app, body }: { app: string; body: ChangeConnectedAppInput }) =>
            authApi.changeConnectedApp({ app, body }),
    })

export const disconnectAppOptions = () =>
    mutationOptions({ mutationFn: (app: string) => authApi.disconnectApp({ app }) })

export const sessionsOptions = () =>
    queryOptions({
        queryKey: authKeys.sessions(),
        queryFn: async ({ signal }) => (await authApi.mySessions({ signal })).items,
    })

export const endSessionOptions = () =>
    mutationOptions({ mutationFn: (session: string) => authApi.endMySession({ session }) })

export const endOtherSessionsOptions = () =>
    mutationOptions({ mutationFn: () => authApi.endMyOtherSessions() })

export const ownAppsOptions = () =>
    queryOptions({
        queryKey: authKeys.ownApps(),
        queryFn: ({ signal }) => authApi.ownApps({ signal }),
    })

/** Gives the new secret, or nothing when the app has none or kept its own. */
export const saveOwnAppOptions = () =>
    mutationOptions({
        mutationFn: async (body: SaveOwnAppInput) => (await authApi.saveOwnApp({ body })) ?? null,
    })

export const newOwnSecretOptions = () =>
    mutationOptions({ mutationFn: (body: NewOwnSecretInput) => authApi.newOwnSecret({ body }) })

export const removeOwnAppOptions = () =>
    mutationOptions({ mutationFn: (body: RemoveOwnAppInput) => authApi.removeOwnApp({ body }) })

export const myProvidersOptions = () =>
    queryOptions({
        queryKey: authKeys.myProviders(),
        queryFn: ({ signal }) => authApi.myProviders({ signal }),
    })

export const linkMyProviderOptions = () =>
    mutationOptions({ mutationFn: (provider: string) => authApi.linkMyProvider({ provider }) })

export const unlinkMyProviderOptions = () =>
    mutationOptions({ mutationFn: (provider: string) => authApi.unlinkMyProvider({ provider }) })

export const myPasswordLinkOptions = () =>
    mutationOptions({ mutationFn: () => authApi.myPasswordLink() })

export const twoStepOptions = () =>
    queryOptions({
        queryKey: authKeys.twoStep(),
        queryFn: ({ signal }) => authApi.twoStep({ signal }),
    })

export const twoStepPreferOptions = () =>
    mutationOptions({ mutationFn: (body: TwoStepPreferInput) => authApi.twoStepPrefer({ body }) })

export const twoStepProveOptions = () =>
    mutationOptions({ mutationFn: (body: TwoStepProveInput) => authApi.twoStepProve({ body }) })

// Signing in again at a linked provider confirms that it is them. The browser goes there and comes back to the settings.
export const signInAgainOptions = () =>
    mutationOptions({ mutationFn: (provider: string) => authApi.signInAgain({ provider }) })

export const twoStepRemoveOptions = () =>
    mutationOptions({ mutationFn: (body: RemoveStepInput) => authApi.twoStepRemove({ body }) })

export const twoStepRecoveryOptions = () =>
    mutationOptions({ mutationFn: () => authApi.twoStepRecovery() })

export type SecondSteps = {
    place: "signing-in" | "settings"
    mail: () => Promise<void>
    check: (body: CodeInput) => Promise<void>
    askPasskey: () => Promise<object>
    sendPasskey: (body: UsePasskeyInput) => Promise<void>
    setup: (init: RequestInit) => ReturnType<AuthApi["stepSetup"]>
    confirm: (body: CodeInput) => ReturnType<AuthApi["stepConfirm"]>
    offerPasskey: () => Promise<object>
    addPasskey: (body: AddPasskeyInput) => ReturnType<AuthApi["stepAddPasskey"]>
}

export const signingInSteps: SecondSteps = {
    place: "signing-in",
    mail: () => authApi.stepMail(),
    check: (body) => authApi.stepCode({ body }),
    askPasskey: () => authApi.stepAskPasskey(),
    sendPasskey: (body) => authApi.stepUsePasskey({ body }),
    setup: (init) => authApi.stepSetup(init),
    confirm: (body) => authApi.stepConfirm({ body }),
    offerPasskey: () => authApi.stepOfferPasskey(),
    addPasskey: (body) => authApi.stepAddPasskey({ body }),
}

export const settingsSteps: SecondSteps = {
    place: "settings",
    mail: () => authApi.twoStepMail(),
    check: (body) => authApi.twoStepProve({ body }),
    askPasskey: () => authApi.twoStepAskPasskey(),
    sendPasskey: (body) => authApi.twoStepUsePasskey({ body }),
    setup: (init) => authApi.twoStepSetup(init),
    confirm: (body) => authApi.twoStepConfirm({ body }),
    offerPasskey: () => authApi.twoStepOfferPasskey(),
    addPasskey: (body) => authApi.twoStepAddPasskey({ body }),
}

export const stepSetupOptions = (steps: SecondSteps) =>
    queryOptions({
        queryKey: authKeys.setup(steps.place),
        queryFn: ({ signal }) => steps.setup({ signal }),
    })

export const signInOptionsOptions = () =>
    queryOptions({
        queryKey: authKeys.signInOptions(),
        queryFn: ({ signal }) => authApi.signInOptions({ signal }),
    })

/** How a kam without a Root is set up now. */
export const showSetupOptions = () =>
    queryOptions({
        queryKey: authKeys.showSetup(),
        queryFn: ({ signal }) => authApi.showSetup({ signal }),
    })

/** The account that a provider's sign-in found, waiting for that account to sign in. */
export const pendingLinkOptions = () =>
    queryOptions({
        queryKey: authKeys.pendingLink(),
        queryFn: ({ signal }) => authApi.pendingLink({ signal }),
        retry: false,
    })

export const cancelPendingLinkOptions = () =>
    mutationOptions({ mutationFn: () => authApi.cancelPendingLink() })

/** Gives the next step, or nothing when the person is signed in. */
export const loginOptions = () =>
    mutationOptions({
        mutationFn: async (body: LoginInput) => (await authApi.login({ body })) ?? null,
    })

export const setupRootOptions = () =>
    mutationOptions({
        mutationFn: async (body: SetupRootInput) => (await authApi.setupRoot({ body })) ?? null,
    })

export const forgotPasswordOptions = () =>
    mutationOptions({ mutationFn: (body: ForgotPasswordInput) => authApi.forgotPassword({ body }) })

export const showPasswordLinkOptions = (token: string) =>
    queryOptions({
        queryKey: authKeys.showPasswordLink(token),
        queryFn: ({ signal }) => authApi.showPasswordLink({ body: { token } }, { signal }),
    })

export const usePasswordLinkOptions = () =>
    mutationOptions({
        mutationFn: async (body: UsePasswordLinkInput) =>
            (await authApi.usePasswordLink({ body })) ?? null,
    })

export const logoutOptions = () =>
    mutationOptions({
        mutationFn: async (body: LogoutInput) => (await authApi.logout({ body })) ?? null,
    })

export const setupBackupsOptions = () =>
    mutationOptions({
        mutationFn: async (body: SetupRestoreInput) => (await authApi.setupBackups({ body })).items,
    })

export const setupCheckOptions = () =>
    mutationOptions({ mutationFn: (body: SetupRestoreInput) => authApi.setupCheck({ body }) })

export const setupRestoreOptions = () =>
    mutationOptions({ mutationFn: (body: SetupRestoreInput) => authApi.setupRestore({ body }) })
