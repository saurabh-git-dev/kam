// Browsers work with bytes here, and the server sends and gets them as base64url text.

export const passkeysHere = () =>
    "PublicKeyCredential" in window && !!navigator.credentials && isSecureContext

function bytes(encoded: string) {
    const plain = atob(encoded.replace(/-/g, "+").replace(/_/g, "/"))
    return Uint8Array.from(plain, (letter) => letter.charCodeAt(0))
}

function text(value: ArrayBuffer | null) {
    if (!value) return undefined
    let plain = ""
    for (const byte of new Uint8Array(value)) plain += String.fromCharCode(byte)
    return btoa(plain).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "")
}

type Key = { id: string; type: "public-key"; transports?: AuthenticatorTransport[] }
const keys = (list?: Key[]) => list?.map((key) => ({ ...key, id: bytes(key.id) }))

// What the browser says when someone cancels is hard to read.
function explain(error: unknown): never {
    const name = error instanceof DOMException ? error.name : ""
    if (name === "InvalidStateError") throw new Error("This device or key is added already.")
    if (name === "NotAllowedError" || name === "AbortError")
        throw new Error("That was cancelled or took too long. Try again.")
    throw new Error("Your browser could not use a passkey here. Use another way.")
}

export type CreateOptions = {
    publicKey: Omit<PublicKeyCredentialCreationOptionsJSON, "excludeCredentials"> & {
        excludeCredentials?: Key[]
    }
}
export type UseOptions = {
    publicKey: Omit<PublicKeyCredentialRequestOptionsJSON, "allowCredentials"> & {
        allowCredentials?: Key[]
    }
}

export async function createPasskey({ publicKey }: CreateOptions) {
    const made = (await navigator.credentials
        .create({
            publicKey: {
                ...(publicKey as unknown as PublicKeyCredentialCreationOptions),
                challenge: bytes(publicKey.challenge),
                user: { ...publicKey.user, id: bytes(publicKey.user.id) },
                excludeCredentials: keys(publicKey.excludeCredentials),
            },
        })
        .catch(explain)) as PublicKeyCredential
    const answer = made.response as AuthenticatorAttestationResponse
    return {
        id: made.id,
        rawId: text(made.rawId),
        type: made.type,
        authenticatorAttachment: made.authenticatorAttachment ?? undefined,
        clientExtensionResults: made.getClientExtensionResults(),
        response: {
            clientDataJSON: text(answer.clientDataJSON),
            attestationObject: text(answer.attestationObject),
            transports: answer.getTransports?.() ?? [],
        },
    }
}

export async function signWithPasskey({ publicKey }: UseOptions) {
    const found = (await navigator.credentials
        .get({
            publicKey: {
                ...(publicKey as unknown as PublicKeyCredentialRequestOptions),
                challenge: bytes(publicKey.challenge),
                allowCredentials: keys(publicKey.allowCredentials),
            },
        })
        .catch(explain)) as PublicKeyCredential
    const answer = found.response as AuthenticatorAssertionResponse
    return {
        id: found.id,
        rawId: text(found.rawId),
        type: found.type,
        authenticatorAttachment: found.authenticatorAttachment ?? undefined,
        clientExtensionResults: found.getClientExtensionResults(),
        response: {
            clientDataJSON: text(answer.clientDataJSON),
            authenticatorData: text(answer.authenticatorData),
            signature: text(answer.signature),
            userHandle: text(answer.userHandle),
        },
    }
}
