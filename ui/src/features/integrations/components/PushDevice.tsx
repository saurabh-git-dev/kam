import type { GetDeliveryAnswer } from "@kam/api"
import { Button } from "@kam/ui"
import { Bell } from "@kam/ui/icons"
import { ErrorText } from "../../../shared/components/ErrorText"
import { usePushDevice } from "../hooks/usePushDevice"
import { productName } from "../../../shared/lib/product"

/** What this browser's web push is now, in one line. */
function state(settings: GetDeliveryAnswer["settings"] | undefined, supported: boolean) {
    if (!settings) return "Checking device…"
    if (!settings.push) return "Disabled in workspace integrations."
    if (!supported) return "Use HTTPS or localhost in a supported browser."
    if (Notification.permission === "denied") return "Allow notifications in browser settings."
    if (settings.registered)
        return "Connected on this browser. Select events below. Signing out disconnects this device."
    return `Receive selected alerts even with the ${productName} tab closed.`
}

/** Web push on this browser, in someone's notification settings. */
export function PushDevice({ workspace }: { workspace: string }) {
    const { query, settings, supported, test, device } = usePushDevice(workspace)
    return (
        <div className="flex flex-wrap items-start gap-2">
            <Bell size={16} aria-hidden className="mt-0.5" />
            <div className="min-w-40 flex-1">
                <strong>Web Push</strong>
                <p className="text-muted">{query.error?.message ?? state(settings, supported)}</p>
                <ErrorText error={device.error} />
                <ErrorText error={test.error} className="mt-1 text-destructive" />
                {test.isSuccess && settings?.registered && (
                    <p role="status" className="mt-1 text-accent">
                        Push service accepted the test. Check your device notifications.
                    </p>
                )}
            </div>
            {settings?.push && settings.registered && supported && (
                <Button
                    variant="outline"
                    disabled={
                        test.isPending || device.isPending || Notification.permission !== "granted"
                    }
                    onClick={() => test.mutate()}
                >
                    <Bell aria-hidden />
                    {test.isPending ? "Sending…" : "Send test notification"}
                </Button>
            )}
            {settings && (settings.registered || (settings.push && supported)) && (
                <Button
                    variant="outline"
                    disabled={device.isPending || test.isPending}
                    onClick={() => device.mutate()}
                >
                    {settings.registered ? "Disconnect" : "Enable on this browser"}
                </Button>
            )}
        </div>
    )
}
