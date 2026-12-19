/// <reference types="vite/client" />
import { createElement, type ReactNode } from "react"
import { MarkPair, type Mark } from "../shared/components/PlatformMarks"

// The vendors the web app knows, one folder each in providers/<point>/<vendor>, as the server has them in
// internal/integrations and internal/signin. Pages ask here what differs between them instead of naming a
// vendor.

/** A kind of code host. Hosts of one family are set up on one page. */
export type CodeHost = {
    kind: string
    name: string
    Mark: Mark
    family: string
    /** What a link to a pull request looks like, for the hint of the link field. */
    example: string
    /** It calls a pull request a merge request. */
    mergeRequests?: boolean
    /** The page of its family, on the one kind that leads it. */
    leads?: CodeHostPage
}

/** What the integrations page says about a family of code hosts. */
export type CodeHostPage = {
    /** Where it is in the list of integrations. */
    rank: number
    name: string
    about: string
    /** Connected with an app of its own instead of with tokens. */
    app?: boolean
    /** For a family connected with tokens: how one is made and what it needs. */
    token?: {
        title: string
        button: string
        placeholder: string
        startPage: string
        /** Who the admin's token belongs to. */
        admin: string
        /** What a token needs to connect the host, and what someone's own token needs. */
        adminRights: string
        personRights: string
        /** Its name at the host, such as "personal access token". */
        name: string
        /** Where a person makes one, after the host's address. */
        path: string
        /** How the host's admin lets it send to a private address; `code` is between backticks. */
        allowAddress: string
    }
}

/** A family of code hosts as the integrations page has it, with every kind in it. */
export type CodeHostFamily = CodeHostPage & {
    id: string
    Mark: Mark
    mergeRequests: boolean
    kinds: CodeHost[]
}

/** A kind of sign-in provider. */
export type SignIn = {
    kind: string
    name: string
    Mark: Mark
    /** Where it is in the menu that adds one. */
    rank: number
    /** Any provider that speaks the protocol: its admin names it and gives its address. */
    open?: boolean
    /** How to register kam there. */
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

/** A provider of models for Pilot. */
export type AIModel = {
    id: string
    Icon: Mark
    label: string
    /** Where it is in the list of providers. */
    rank: number
    text: string
    /** Where a key is made. */
    keys: string
    placeholder: string
    /** The admin picks the model; otherwise kam picks it. */
    choosesModel?: boolean
    /** What to know about where questions go. */
    note?: string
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

/** A kind of code host, if the web app knows it. */
export const codeHost = (kind?: string) => codeHosts.find((one) => one.kind === kind)

/** The code host connected with an app of the workspace. A development link without a host is there. */
export const appCodeHost = codeHosts.find((one) => one.leads?.app)!

const familyMark = (kinds: CodeHost[]): Mark =>
    kinds.length === 1
        ? kinds[0].Mark
        : function FamilyMark({ size }: { size?: number }) {
              return createElement(MarkPair, { first: kinds[0].Mark, second: kinds[1].Mark, size })
          }

/** The families of code hosts, in the order of the integrations page. */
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

/** The family of a kind of code host. */
export const familyOf = (kind?: string) =>
    codeHostFamilies.find((one) => one.id === codeHost(kind)?.family)

/** A family of code hosts by its id. */
export const codeHostFamily = (id?: string) => codeHostFamilies.find((one) => one.id === id)

/** A kind of sign-in provider, if the web app knows it. */
export const signIn = (kind?: string) => signIns.find((one) => one.kind === kind)

/** The mark of a sign-in provider; one the web app doesn't know gets the mark of the open kind. */
export const signInMark = (kind?: string) => (signIn(kind) ?? signIns.find((one) => one.open)!).Mark
