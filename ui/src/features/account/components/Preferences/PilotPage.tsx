import { Button, Picker } from "@kam/ui"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { can, type Me } from "../../../../shared/lib/me"
import { PilotMemory } from "../../../pilot/components/Memory"
import { usePilotStatus } from "../../../pilot/usePilotStatus"
import { Rows, Section, Summary } from "../../../settings/SettingsParts"
import { usePreferencesForm } from "./Pages"
import { Source } from "./Source"

/** Pilot for the person: the model a new chat starts with, and what Pilot remembers. */
export function PilotPage({ workspace, me }: { workspace: string; me: Me }) {
    const { form, state } = usePreferencesForm()
    const status = usePilotStatus(workspace)
    const models = status.data?.models ?? []
    const chosen = form?.value.pilot?.model
    const model = models.find((one) => one.id === chosen)
    return (
        <Section
            title="Pilot"
            about="The model your new chats start with, and what Pilot remembers for you."
        >
            {state}
            <ErrorText error={status.error} />
            {form && (
                <>
                    <Summary
                        facts={[
                            {
                                label: "New chats start with",
                                value: model?.name ?? "The workspace's default",
                            },
                            { label: "Models you can use", value: models.length },
                        ]}
                    />
                    <Rows>
                        <div className="flex items-center justify-between gap-5 px-4 py-3">
                            <div className="min-w-0">
                                Default chat model
                                <small className="mt-px block text-xs text-ink-faint">
                                    A chat can still change it.
                                </small>
                            </div>
                            <div className="flex items-center gap-3">
                                <Source form={form} path="pilot.model" />
                                <Picker
                                    label="Model"
                                    options={models.map((one) => ({
                                        value: one.id,
                                        label: one.name,
                                    }))}
                                    value={chosen}
                                    disabled={form.disabled || !models.length}
                                    onChange={(id) => form.set({ pilot: { model: id } })}
                                    trigger={
                                        <Button type="button" variant="outline">
                                            {model?.name ?? "Choose a model"}
                                        </Button>
                                    }
                                />
                            </div>
                        </div>
                    </Rows>
                </>
            )}
            {can(me, "memories.read") && (
                <div className="mt-8">
                    <h3 className="mb-3 font-semibold">Memory</h3>
                    <PilotMemory workspace={workspace} />
                </div>
            )}
        </Section>
    )
}
