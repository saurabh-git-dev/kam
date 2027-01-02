import { useQuery } from "@tanstack/react-query"
import { productName } from "../../shared/lib/product"
import { featureKeys, featuresOptions, saveFeaturesOptions } from "../../shared/api/hooks/features"
import { useAction } from "../../shared/api/useAction"
import { ErrorText } from "../../shared/components/ErrorText"
import { LoadingRows } from "../../shared/components/Loading"
import { can, useMe } from "../../shared/lib/me"
import { workspaceFeatures } from "./featureNames"
import { Rows, Section, Summary, SwitchRow } from "./SettingsParts"

const projects = (count: number) =>
    count === 1 ? "1 project turns it off." : count + " projects turn it off."

/** The parts of the product the workspace has on. Off hides a part everywhere and keeps its data. */
export function Features() {
    const features = useQuery(featuresOptions())
    const save = useAction(saveFeaturesOptions(), [featureKeys.features])
    const manage = can(useMe().data, "features.manage")
    const data = features.data
    const on = data ? workspaceFeatures.filter(([id]) => data[id]).length : 0
    return (
        <Section
            title="Features"
            about={`Turn parts of ${productName} on or off for everyone. Off hides them everywhere and keeps their data; turning one on again brings it back.`}
        >
            <ErrorText error={features.error ?? save.error} />
            {!data ? (
                features.isPending && <LoadingRows label="Loading features" />
            ) : (
                <>
                    <Summary
                        facts={[
                            { label: "On", value: on, tone: "good" },
                            {
                                label: "Off",
                                value: workspaceFeatures.length - on,
                                tone: on < workspaceFeatures.length ? "off" : undefined,
                            },
                            {
                                label: "Turned off in projects",
                                value: Object.values(data.offInProjects).reduce((a, b) => a + b, 0),
                            },
                        ]}
                    />
                    <Rows>
                        {workspaceFeatures.map(([id, name, about]) => {
                            const off = data.offInProjects[id] ?? 0
                            return (
                                <SwitchRow
                                    key={id}
                                    name={name}
                                    about={off && data[id] ? about + " " + projects(off) : about}
                                    checked={data[id]}
                                    disabled={!manage || save.isPending}
                                    onChange={(value) => save.mutate({ [id]: value })}
                                />
                            )
                        })}
                    </Rows>
                </>
            )}
        </Section>
    )
}
