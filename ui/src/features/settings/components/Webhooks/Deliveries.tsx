import type { Delivery, Webhook } from "@kam/api"
import { useQuery } from "@tanstack/react-query"
import { Badge, Button } from "@kam/ui"
import { RefreshCw } from "@kam/ui/icons"
import {
    repeatWebhookDeliveryOptions,
    testWebhookOptions,
    webhookDeliveriesOptions,
} from "../../../../shared/api/hooks/webhooks"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { fullText } from "../../../../shared/lib/dates"
import { useChanges } from "../../hooks/useSettings"
import { IconAction, List, Listed, Row, RowText } from "../Kit/Lists"
import { events, useSave } from "./WebhookFields"
import { productName } from "../../../../shared/lib/product"

/** How a message went, for its badge. */
function state(row: Delivery): { text: string; variant: "secondary" | "destructive" | "outline" } {
    if (row.sentAt) return { text: "Arrived", variant: "secondary" }
    if (row.attempts)
        return {
            text: row.status ? "Refused (" + row.status + ")" : "No answer",
            variant: "destructive",
        }
    return { text: row.dueAt ? "Waiting" : "Not sent", variant: "outline" }
}

function about(row: Delivery) {
    const parts = [fullText(row.createdAt)]
    if (row.problem) parts.push(row.problem === "off" ? "Turned off first" : row.problem)
    if (row.dueAt && row.attempts > 0) parts.push("Next try " + fullText(row.dueAt))
    return parts.join(" · ")
}

/** The last messages of a webhook, how each went, and sending one again or a test. */
export function Deliveries({ one }: { one: Webhook }) {
    const list = useQuery({
        ...webhookDeliveriesOptions(one.id),
        // What was just sent shows its result by itself.
        refetchInterval: (query) =>
            query.state.data?.some(
                (row) => row.dueAt && new Date(row.dueAt).getTime() < Date.now() + 5000,
            )
                ? 1500
                : false,
    })
    const test = useSave(testWebhookOptions())
    const repeat = useSave(repeatWebhookDeliveryOptions())
    const save = useChanges([test, repeat])
    return (
        <section className="grid gap-2" aria-label="Last messages">
            <div className="flex items-center justify-between gap-3">
                <h3 className="font-semibold">Last messages</h3>
                <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    disabled={save.isPending}
                    onClick={() => test.mutate(one.id)}
                >
                    Send test
                </Button>
            </div>
            <Listed list={list} empty={!list.data?.length && "Nothing sent yet."}>
                {(rows) => (
                    <List label="Messages">
                        {rows.map((row) => {
                            const now = state(row)
                            return (
                                <Row key={row.id}>
                                    <RowText
                                        title={
                                            (row.event === "test" ? "Test" : events[row.event]) +
                                            (row.item ? " · " + row.item : "")
                                        }
                                        about={about(row)}
                                    />
                                    <Badge variant={now.variant}>{now.text}</Badge>
                                    {!row.dueAt && (one.enabled || row.event === "test") && (
                                        <IconAction
                                            label="Send again"
                                            disabled={save.isPending}
                                            onClick={() =>
                                                repeat.mutate({ webhook: one.id, delivery: row.id })
                                            }
                                        >
                                            <RefreshCw size={14} />
                                        </IconAction>
                                    )}
                                </Row>
                            )
                        })}
                    </List>
                )}
            </Listed>
            <ErrorText error={save.error} />
            <small>
                {productName} tries up to six times over almost nine hours, and keeps this list for
                seven days.
            </small>
        </section>
    )
}
