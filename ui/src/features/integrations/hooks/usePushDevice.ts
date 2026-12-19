import { useMutation, useQuery } from "@tanstack/react-query"
import {
    getDeliveryOptions,
    pushDeviceOptions,
    testPushOptions,
} from "../../../shared/api/hooks/inbox"
import { Refused } from "../../../shared/lib/request"

export function useDelivery(workspace: string) {
    return useQuery(getDeliveryOptions(workspace))
}

/** Whether this browser can get web push at all. */
const pushSupported = () =>
    window.isSecureContext &&
    "serviceWorker" in navigator &&
    "PushManager" in window &&
    "Notification" in window

/** Waits until a new service worker runs, for at most 15 seconds. */
function activated(worker: ServiceWorker) {
    if (worker.state === "activated") return Promise.resolve()
    return new Promise<void>((resolve, reject) => {
        const timer = setTimeout(
            () => reject(Error("Notification setup timed out. Try again.")),
            15000,
        )
        worker.addEventListener("statechange", () => {
            if (worker.state === "activated") {
                clearTimeout(timer)
                resolve()
            }
        })
    })
}

/** This browser's web push: connecting or disconnecting it, and sending it a test. */
export function usePushDevice(workspace: string) {
    const query = useDelivery(workspace)
    const settings = query.data?.settings
    const supported = pushSupported()
    const testPush = useMutation(testPushOptions())
    const push = useMutation(pushDeviceOptions())
    const test = useMutation({
        mutationFn: async () => {
            const status = await testPush.mutateAsync().then(
                () => 200,
                (error) => (error instanceof Refused ? error.status : 0),
            )
            if (status === 409 || status === 410) {
                await query.refetch()
                throw Error(
                    "This connection is unavailable. Check workspace settings and reconnect this browser.",
                )
            }
            if (status === 429) throw Error("Please wait a moment before testing again.")
            if (status !== 200) throw Error("Could not send the test notification. Try again.")
        },
    })
    const device = useMutation({
        onMutate: () => test.reset(),
        mutationFn: async () => {
            if (!settings) return
            const scope = "/kam-push/" + encodeURIComponent(workspace) + "/"
            if (settings.registered) {
                await push.mutateAsync({ disconnect: true })
                if (supported) {
                    const registration = await navigator.serviceWorker.getRegistration(scope)
                    if (registration?.scope === new URL(scope, location.origin).href)
                        await (await registration.pushManager.getSubscription())?.unsubscribe()
                }
                return
            }
            if ((await Notification.requestPermission()) !== "granted")
                throw Error("Allow notifications in your browser’s site settings.")
            const registration = await navigator.serviceWorker.register("/kam-push.js", {
                scope,
            })
            const worker = registration.installing ?? registration.waiting ?? registration.active
            if (!worker) throw Error("Could not start notifications.")
            await activated(worker)
            const previous = await registration.pushManager.getSubscription()
            if (previous) await previous.unsubscribe()
            const applicationServerKey = Uint8Array.from(
                atob(settings.publicKey.replace(/-/g, "+").replace(/_/g, "/")),
                (c) => c.charCodeAt(0),
            )
            const subscription = await registration.pushManager.subscribe({
                userVisibleOnly: true,
                applicationServerKey,
            })
            // The browser's own form of it: the address and the keys.
            const { endpoint = "", keys = {} } = subscription.toJSON()
            await push.mutateAsync({
                subscription: {
                    endpoint,
                    keys: { auth: keys.auth ?? "", p256dh: keys.p256dh ?? "" },
                },
                publicKey: settings.publicKey,
            })
        },
        onSuccess: () => query.refetch(),
    })
    return { query, settings, supported, test, device }
}
