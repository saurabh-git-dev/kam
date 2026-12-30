/// <reference types="vite/client" />
import { createElement, type ComponentType, type ReactNode } from "react"
import { MarkPair, type Mark } from "../shared/components/PlatformMarks"

// The vendors the web app knows, one folder each in providers/<point>/<vendor>, as the server has them in
// internal/integrations and internal/signin. Pages ask here what differs between them instead of naming a
// vendor.

export type CodeHost = {
    kind: string
    name: string
    Mark: Mark
    family: string
    example: string
    mergeRequests?: boolean
    /** Where a mention of an item links it, when not also in commit messages. */
    mentions?: string
    /** The page of its family, on the one kind that leads it. */
    leads?: CodeHostPage
}

export type CodeHostPage = {
    rank: number
    name: string
    about: string
    app?: boolean
    /** For a family connected with tokens: how one is made and what it needs. */
    token?: {
        title: string
        button: string
        placeholder: string
        startPage: string
        admin: string
        /** What a token needs to connect the host, and what someone's own token needs. */
        adminRights: string
        personRights: string
        name: string
        path: string
        /** How the host's admin lets it send to a private address; `code` is between backticks. */
        allowAddress: string
    }
}

export type CodeHostFamily = CodeHostPage & {
    id: string
    Mark: Mark
    mergeRequests: boolean
    kinds: CodeHost[]
}

export type SignIn = {
    kind: string
    name: string
    Mark: Mark
    rank: number
    /** Any provider that speaks the protocol: its admin names it and gives its address. */
    open?: boolean
    setUp: ReactNode
    returnName: string
    from: string
    fromHint: string
    fromAbout: string
    value: string
    roles: string
    /** What saving says once the provider accepted the client. */
    tested?: string
}

export type ConversationService = {
    kind: string
    name: string
    Mark: Mark
    /** Where a change made from the service came from, after the name of who made it. */
    Source?: ComponentType<{ itemURL: string; commentId: number }>
}

export type AIModel = {
    id: string
    Icon: Mark
    label: string
    rank: number
    text: string
    keys: string
    placeholder: string
}

const loaded = <T>(modules: Record<string, { default: T }>) =>
    Object.values(modules).map((one) => one.default)

export const codeHosts = loaded(
    import.meta.glob<{ default: CodeHost }>("./codehost/*/index.ts", { eager: true }),
)
export const signIns = loaded(
    import.meta.glob<{ default: SignIn }>("./auth/*/index.ts", { eager: true }),
).toSorted((a, b) => a.rank - b.rank)

export const aiModels = loaded(
    import.meta.glob<{ default: AIModel }>("./ai/*/index.ts", { eager: true }),
).toSorted((a, b) => a.rank - b.rank)

export const conversationServices = loaded(
    import.meta.glob<{ default: ConversationService }>("./externalconversation/*/index.ts", {
        eager: true,
    }),
)

export const conversationService = (kind?: string) =>
    conversationServices.find((one) => one.kind === kind)

/** The conversation service that a source such as conversation:slack names, as changes and counts carry it. */
export const conversationSource = (source: string) =>
    source.startsWith("conversation:")
        ? { kind: source.slice(13), ...conversationService(source.slice(13)) }
        : undefined

export const codeHost = (kind?: string) => codeHosts.find((one) => one.kind === kind)

/** The code host connected with an app of the workspace. A development link without a host is there. */
export const appCodeHost = codeHosts.find((one) => one.leads?.app)!

const familyMark = (kinds: CodeHost[]): Mark =>
    kinds.length === 1
        ? kinds[0].Mark
        : function FamilyMark({ size }: { size?: number }) {
              return createElement(MarkPair, { first: kinds[0].Mark, second: kinds[1].Mark, size })
          }

export const codeHostFamilies: CodeHostFamily[] = codeHosts
    .flatMap((lead) => {
        if (!lead.leads) return []
        const kinds = [
            lead,
            ...codeHosts.filter((one) => one.family === lead.family && one !== lead),
        ]
        return [
            {
                ...lead.leads,
                id: lead.family,
                Mark: familyMark(kinds),
                mergeRequests: !!lead.mergeRequests,
                kinds,
            },
        ]
    })
    .toSorted((a, b) => a.rank - b.rank)

export const familyOf = (kind?: string) =>
    codeHostFamilies.find((one) => one.id === codeHost(kind)?.family)

export const codeHostFamily = (id?: string) => codeHostFamilies.find((one) => one.id === id)

export const signIn = (kind?: string) => signIns.find((one) => one.kind === kind)

/** The mark of a sign-in provider; one the web app doesn't know gets the mark of the open kind. */
export const signInMark = (kind?: string) => (signIn(kind) ?? signIns.find((one) => one.open)!).Mark
